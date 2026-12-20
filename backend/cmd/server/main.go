package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jimitchavdadev/wastewise/internal/routing"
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
	mux.HandleFunc("GET /api/v1/analytics", s.handleAnalytics)
	return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	errDB := s.db.Ping(r.Context())
	errRdb := s.rdb.Ping(r.Context()).Err()
	writeJSON(w, 200, map[string]any{
		"status":  "ok",
		"service": "wastewise-api",
		"db":      errDB == nil,
		"redis":   errRdb == nil,
		"nats":    s.nc != nil && s.nc.IsConnected(),
	})
}

func (s *Server) handleListBins(w http.ResponseWriter, r *http.Request) {
	bins, err := s.fetchBins(r.Context())
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, bins)
}

func (s *Server) handleReportFill(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BinID   string `json:"bin_id"`
		FillPct int    `json:"fill_pct"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.BinID == "" || req.FillPct < 0 || req.FillPct > 100 {
		writeJSON(w, 400, map[string]string{"error": "Invalid bin fill report"})
		return
	}
	needsPickup := req.FillPct >= 75
	tag, err := s.db.Exec(r.Context(), `UPDATE bins SET fill_pct = $1, needs_pickup = $2 WHERE bin_id = $3`, req.FillPct, needsPickup, req.BinID)
	if err != nil || tag.RowsAffected() == 0 {
		writeJSON(w, 404, map[string]string{"error": "Bin not found"})
		return
	}
	writeJSON(w, 200, map[string]any{"bin_id": req.BinID, "fill_pct": req.FillPct, "needs_pickup": needsPickup})
}

func (s *Server) handleCollectBin(w http.ResponseWriter, r *http.Request) {
	binID := r.PathValue("id")
	var stream string
	err := s.db.QueryRow(r.Context(), `UPDATE bins SET fill_pct = 0, needs_pickup = false WHERE bin_id = $1 RETURNING stream`, binID).Scan(&stream)
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "Bin not found"})
		return
	}
	_, _ = s.db.Exec(r.Context(), `INSERT INTO collection_logs (bin_id, stream, weight_kg) VALUES ($1, $2, $3)`, binID, stream, 42.5)
	if s.nc != nil && s.nc.IsConnected() {
		_ = s.nc.Publish("wastewise.collections", []byte(binID))
	}
	writeJSON(w, 200, map[string]any{"bin_id": binID, "collected": true, "stream": stream})
}

func (s *Server) handlePlanRoute(w http.ResponseWriter, r *http.Request) {
	bins, err := s.fetchBins(r.Context())
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	plan := routing.OptimizeCollectionRoute(bins, 37.774, -122.411)
	if b, err := json.Marshal(plan); err == nil {
		_ = s.rdb.Set(r.Context(), "wastewise:latest_route", string(b), 5*time.Minute).Err()
	}
	writeJSON(w, 200, plan)
}

func (s *Server) handleListMissed(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(r.Context(), `SELECT id, bin_id, zone, notes, status, created_at FROM missed_pickups ORDER BY created_at DESC LIMIT 20`)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id int
		var binID, zone, notes, status string
		var createdAt time.Time
		if err := rows.Scan(&id, &binID, &zone, &notes, &status, &createdAt); err == nil {
			out = append(out, map[string]any{"id": id, "bin_id": binID, "zone": zone, "notes": notes, "status": status, "created_at": createdAt})
		}
	}
	writeJSON(w, 200, out)
}

func (s *Server) handleCreateMissed(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BinID string `json:"bin_id"`
		Zone  string `json:"zone"`
		Notes string `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.BinID == "" {
		writeJSON(w, 400, map[string]string{"error": "Invalid missed pickup payload"})
		return
	}
	var id int
	err := s.db.QueryRow(r.Context(), `INSERT INTO missed_pickups (bin_id, zone, notes) VALUES ($1,$2,$3) RETURNING id`, req.BinID, req.Zone, req.Notes).Scan(&id)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 201, map[string]any{"id": id, "status": "OPEN"})
}

func (s *Server) handleAnalytics(w http.ResponseWriter, r *http.Request) {
	var totalKg, recycledKg float64
	_ = s.db.QueryRow(r.Context(), `SELECT COALESCE(SUM(weight_kg), 0), COALESCE(SUM(CASE WHEN stream IN ('RECYCLING','COMPOST') THEN weight_kg ELSE 0 END), 0) FROM collection_logs`).Scan(&totalKg, &recycledKg)
	diversion := 0.0
	if totalKg > 0 {
		diversion = (recycledKg / totalKg) * 100.0
	}
	var missed int
	_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM missed_pickups WHERE status = 'OPEN'`).Scan(&missed)
	writeJSON(w, 200, map[string]any{
		"totalCollectedKg":   totalKg,
		"recycledKg":         recycledKg,
		"diversionRatePct":   int(diversion + 0.5),
		"openMissedPickups":  missed,
	})
}

func (s *Server) fetchBins(ctx context.Context) ([]routing.BinStop, error) {
	rows, err := s.db.Query(ctx, `SELECT bin_id, zone, stream, fill_pct, latitude, longitude, needs_pickup FROM bins ORDER BY fill_pct DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []routing.BinStop{}
	for rows.Next() {
		var b routing.BinStop
		if err := rows.Scan(&b.BinID, &b.Zone, &b.Stream, &b.FillPct, &b.Latitude, &b.Longitude, &b.NeedsPickup); err == nil {
			out = append(out, b)
		}
	}
	return out, nil
}

func initSchemaAndSeed(ctx context.Context, db *pgxpool.Pool) error {
	_, err := db.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS bins (
			bin_id TEXT PRIMARY KEY,
			zone TEXT NOT NULL,
			stream TEXT NOT NULL,
			fill_pct INT NOT NULL,
			latitude DOUBLE PRECISION NOT NULL,
			longitude DOUBLE PRECISION NOT NULL,
			needs_pickup BOOLEAN NOT NULL DEFAULT FALSE
		);
		CREATE TABLE IF NOT EXISTS collection_logs (
			id SERIAL PRIMARY KEY,
			bin_id TEXT NOT NULL,
			stream TEXT NOT NULL,
			weight_kg DOUBLE PRECISION NOT NULL,
			collected_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE TABLE IF NOT EXISTS missed_pickups (
			id SERIAL PRIMARY KEY,
			bin_id TEXT NOT NULL,
			zone TEXT NOT NULL,
			notes TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'OPEN',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`)
	if err != nil {
		return err
	}
	var cnt int
	_ = db.QueryRow(ctx, `SELECT COUNT(*) FROM bins`).Scan(&cnt)
	if cnt > 0 {
		return nil
	}
	_, err = db.Exec(ctx, `
		INSERT INTO bins (bin_id, zone, stream, fill_pct, latitude, longitude, needs_pickup) VALUES
		('BIN-101', 'Downtown', 'RECYCLING', 88, 37.779, -122.415, true),
		('BIN-102', 'Mission', 'LANDFILL', 42, 37.762, -122.421, false),
		('BIN-103', 'SoMa', 'COMPOST', 91, 37.776, -122.405, true),
		('BIN-104', 'Sunset', 'RECYCLING', 78, 37.758, -122.482, true);
		INSERT INTO collection_logs (bin_id, stream, weight_kg) VALUES ('BIN-101', 'RECYCLING', 52.0), ('BIN-102', 'LANDFILL', 38.0);
	`)
	return err
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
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
