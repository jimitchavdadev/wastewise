package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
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

	// 1. Report fill level and verify route plan
	repBody, _ := json.Marshal(map[string]any{"bin_id": "BIN-101", "fill_pct": 85})
	repReq := httptest.NewRequest(http.MethodPost, "/api/v1/bins/report", bytes.NewReader(repBody))
	repRec := httptest.NewRecorder()
	h.ServeHTTP(repRec, repReq)
	if repRec.Code != http.StatusOK {
		t.Fatalf("expected 200 report fill, got %d: %s", repRec.Code, repRec.Body.String())
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/routes/plan", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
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

	// 2. Reject invalid missed pickup (unknown bin & blank notes)
	badBody, _ := json.Marshal(map[string]string{"bin_id": "FAKE-999", "zone": "", "notes": "   "})
	badReq := httptest.NewRequest(http.MethodPost, "/api/v1/missed-pickups", bytes.NewReader(badBody))
	badRec := httptest.NewRecorder()
	h.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for blank notes, got %d", badRec.Code)
	}

	// 3. Reject unknown bin on valid notes
	unkBody, _ := json.Marshal(map[string]string{"bin_id": "FAKE-999", "zone": "Downtown", "notes": "Missing bin"})
	unkReq := httptest.NewRequest(http.MethodPost, "/api/v1/missed-pickups", bytes.NewReader(unkBody))
	unkRec := httptest.NewRecorder()
	h.ServeHTTP(unkRec, unkReq)
	if unkRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown bin, got %d", unkRec.Code)
	}

	// 4. Report valid missed pickup and resolve it
	body, _ := json.Marshal(map[string]string{"bin_id": "BIN-101", "zone": "Downtown", "notes": "Blocked alley"})
	mReq := httptest.NewRequest(http.MethodPost, "/api/v1/missed-pickups", bytes.NewReader(body))
	mRec := httptest.NewRecorder()
	h.ServeHTTP(mRec, mReq)
	if mRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 missed pickup, got %d: %s", mRec.Code, mRec.Body.String())
	}
	var created struct {
		ID int `json:"id"`
	}
	_ = json.Unmarshal(mRec.Body.Bytes(), &created)

	resReq := httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/api/v1/missed-pickups/%d/resolve", created.ID), nil)
	resRec := httptest.NewRecorder()
	h.ServeHTTP(resRec, resReq)
	if resRec.Code != http.StatusOK {
		t.Fatalf("expected 200 resolve missed pickup, got %d", resRec.Code)
	}

	// 5. Reject collecting an already empty bin
	cReq1 := httptest.NewRequest(http.MethodPost, "/api/v1/bins/BIN-104/collect", nil)
	cRec1 := httptest.NewRecorder()
	h.ServeHTTP(cRec1, cReq1)
	if cRec1.Code == http.StatusOK {
		cReq2 := httptest.NewRequest(http.MethodPost, "/api/v1/bins/BIN-104/collect", nil)
		cRec2 := httptest.NewRecorder()
		h.ServeHTTP(cRec2, cReq2)
		if cRec2.Code != http.StatusConflict {
			t.Fatalf("expected 409 collecting already-empty bin, got %d", cRec2.Code)
		}
	}
	// Restore BIN-104 fill for demo seed consistency
	restoreBody, _ := json.Marshal(map[string]any{"bin_id": "BIN-104", "fill_pct": 78})
	restoreReq := httptest.NewRequest(http.MethodPost, "/api/v1/bins/report", bytes.NewReader(restoreBody))
	h.ServeHTTP(httptest.NewRecorder(), restoreReq)
}
