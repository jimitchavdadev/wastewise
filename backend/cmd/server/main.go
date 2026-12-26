package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"github.com/redis/go-redis/v9"
)

type Server struct {
	db  *pgxpool.Pool
	rdb *redis.Client
	nc  *nats.Conn
}

func main() {
	ctx := context.Background()
	dbURL := envOr("DATABASE_URL", "postgresql://wastewise:wastewise_dev_password@127.0.0.1:15506/wastewise")
	db, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer db.Close()

	if err := initSchemaAndSeed(ctx, db); err != nil {
		log.Fatalf("schema/seed: %v", err)
	}

	rdb := redis.NewClient(&redis.Options{Addr: envOr("REDIS_ADDR", "127.0.0.1:16406")})
	defer rdb.Close()

	var nc *nats.Conn
	if conn, err := nats.Connect(envOr("NATS_URL", "nats://127.0.0.1:14226")); err == nil {
		nc = conn
		defer nc.Close()
	}

	srv := &Server{db: db, rdb: rdb, nc: nc}
	port := envOr("API_PORT", "14106")
	log.Printf("WasteWise API listening on http://127.0.0.1:%s/api/v1", port)
	log.Fatal(http.ListenAndServe(":"+port, withCORS(srv.routes())))
}

func (s *Server) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", s.handleHealth)
	mux.HandleFunc("GET /api/v1/bins", s.handleListBins)
	mux.HandleFunc("POST /api/v1/bins/report", s.handleReportFill)
	mux.HandleFunc("POST /api/v1/bins/{id}/collect", s.handleCollectBin)
	mux.HandleFunc("POST /api/v1/routes/plan", s.handlePlanRoute)
	mux.HandleFunc("GET /api/v1/missed-pickups", s.handleListMissed)
	mux.HandleFunc("POST /api/v1/missed-pickups", s.handleCreateMissed)
	mux.HandleFunc("PATCH /api/v1/missed-pickups/{id}/resolve", s.handleResolveMissed)
	mux.HandleFunc("GET /api/v1/analytics", s.handleAnalytics)
	return mux
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func withCORS(next http.Handler) http.Handler {
	allowed := strings.Split(envOr("CORS_ORIGIN", "http://127.0.0.1:13106,http://localhost:13106"), ",")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		for _, candidate := range allowed {
			c := strings.TrimSpace(candidate)
			if c == "*" || (origin != "" && origin == c) {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				break
			}
		}
		if w.Header().Get("Access-Control-Allow-Origin") == "" && len(allowed) > 0 {
			w.Header().Set("Access-Control-Allow-Origin", strings.TrimSpace(allowed[0]))
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func envOr(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}
