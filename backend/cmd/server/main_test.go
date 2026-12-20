package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func TestWasteWiseLiveIntegration(t *testing.T) {
	ctx := context.Background()
	db, err := pgxpool.New(ctx, "postgresql://wastewise:wastewise_dev_password@127.0.0.1:15506/wastewise")
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer db.Close()
	if err := initSchemaAndSeed(ctx, db); err != nil {
		t.Fatalf("seed: %v", err)
	}
	rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:16406"})
	defer rdb.Close()

	srv := &Server{db: db, rdb: rdb}
	h := srv.routes()

	// 1. Plan optimized route
	req := httptest.NewRequest(http.MethodPost, "/api/v1/routes/plan", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("expected 200 route plan, got %d", rec.Code)
	}
	var plan struct {
		Stops []struct {
			BinID string `json:"bin_id"`
		} `json:"stops"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &plan)
	if len(plan.Stops) == 0 {
		t.Fatal("expected at least 1 stop in route plan")
	}

	// 2. Report missed pickup
	body, _ := json.Marshal(map[string]string{"bin_id": "BIN-101", "zone": "Downtown", "notes": "Blocked alley"})
	mReq := httptest.NewRequest(http.MethodPost, "/api/v1/missed-pickups", bytes.NewReader(body))
	mRec := httptest.NewRecorder()
	h.ServeHTTP(mRec, mReq)
	if mRec.Code != 201 {
		t.Fatalf("expected 201 missed pickup, got %d", mRec.Code)
	}
}
