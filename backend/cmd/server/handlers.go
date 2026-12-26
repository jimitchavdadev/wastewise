package main

import (
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jimitchavdadev/wastewise/internal/routing"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	errDB := s.db.Ping(r.Context())
	errRdb := s.rdb.Ping(r.Context()).Err()
	status := "ok"
	code := http.StatusOK
	if errDB != nil {
		status = "degraded"
		code = http.StatusServiceUnavailable
	}
	writeJSON(w, code, map[string]any{
		"status":  status,
		"service": "wastewise-api",
		"db":      errDB == nil,
		"redis":   errRdb == nil,
		"nats":    s.nc != nil && s.nc.IsConnected(),
	})
}

func (s *Server) handleListBins(w http.ResponseWriter, r *http.Request) {
	bins, err := s.fetchBins(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, bins)
}

func (s *Server) handleReportFill(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BinID   string `json:"bin_id"`
		FillPct int    `json:"fill_pct"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.BinID) == "" || req.FillPct < 0 || req.FillPct > 100 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid bin fill report (fill_pct must be 0..100)"})
		return
	}
	needsPickup := req.FillPct >= 75
	tag, err := s.db.Exec(r.Context(), `UPDATE bins SET fill_pct = $1, needs_pickup = $2 WHERE bin_id = $3`, req.FillPct, needsPickup, strings.TrimSpace(req.BinID))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if tag.RowsAffected() == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Bin not found"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bin_id": strings.TrimSpace(req.BinID), "fill_pct": req.FillPct, "needs_pickup": needsPickup})
}

func (s *Server) handleCollectBin(w http.ResponseWriter, r *http.Request) {
	binID := r.PathValue("id")
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer tx.Rollback(r.Context())

	var stream string
	var fillPct int
	err = tx.QueryRow(r.Context(), `SELECT stream, fill_pct FROM bins WHERE bin_id = $1 FOR UPDATE`, binID).Scan(&stream, &fillPct)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Bin not found"})
		return
	}
	if fillPct == 0 {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Bin is already empty"})
		return
	}

	weightKg := math.Round(float64(fillPct)*0.6*10) / 10
	if _, err := tx.Exec(r.Context(), `UPDATE bins SET fill_pct = 0, needs_pickup = false WHERE bin_id = $1`, binID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if _, err := tx.Exec(r.Context(), `INSERT INTO collection_logs (bin_id, stream, weight_kg) VALUES ($1, $2, $3)`, binID, stream, weightKg); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if s.nc != nil && s.nc.IsConnected() {
		_ = s.nc.Publish("wastewise.collections", []byte(binID))
	}
	writeJSON(w, http.StatusOK, map[string]any{"bin_id": binID, "collected": true, "stream": stream, "weight_kg": weightKg})
}

func (s *Server) handlePlanRoute(w http.ResponseWriter, r *http.Request) {
	bins, err := s.fetchBins(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	plan := routing.OptimizeCollectionRoute(bins, 37.774, -122.411)
	if b, err := json.Marshal(plan); err == nil {
		_ = s.rdb.Set(r.Context(), "wastewise:latest_route", string(b), 5*time.Minute).Err()
	}
	writeJSON(w, http.StatusOK, plan)
}

func (s *Server) handleListMissed(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(r.Context(), `SELECT id, bin_id, zone, notes, status, created_at FROM missed_pickups ORDER BY created_at DESC LIMIT 20`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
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
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCreateMissed(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BinID string `json:"bin_id"`
		Zone  string `json:"zone"`
		Notes string `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON payload"})
		return
	}
	binID := strings.TrimSpace(req.BinID)
	notes := strings.TrimSpace(req.Notes)
	if binID == "" || notes == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bin_id and notes are required"})
		return
	}
	var actualZone string
	if err := s.db.QueryRow(r.Context(), `SELECT zone FROM bins WHERE bin_id = $1`, binID).Scan(&actualZone); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Referenced bin_id not found"})
		return
	}
	zone := strings.TrimSpace(req.Zone)
	if zone == "" {
		zone = actualZone
	}
	var id int
	err := s.db.QueryRow(r.Context(), `INSERT INTO missed_pickups (bin_id, zone, notes) VALUES ($1,$2,$3) RETURNING id`, binID, zone, notes).Scan(&id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "bin_id": binID, "zone": zone, "status": "OPEN"})
}

func (s *Server) handleResolveMissed(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid missed pickup ID"})
		return
	}
	var status string
	err = s.db.QueryRow(r.Context(), `SELECT status FROM missed_pickups WHERE id = $1`, id).Scan(&status)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Missed pickup not found"})
		return
	}
	if status == "RESOLVED" {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Missed pickup is already resolved"})
		return
	}
	if _, err := s.db.Exec(r.Context(), `UPDATE missed_pickups SET status = 'RESOLVED' WHERE id = $1`, id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "status": "RESOLVED"})
}

func (s *Server) handleAnalytics(w http.ResponseWriter, r *http.Request) {
	var totalKg, recycledKg float64
	if err := s.db.QueryRow(r.Context(), `SELECT COALESCE(SUM(weight_kg), 0), COALESCE(SUM(CASE WHEN stream IN ('RECYCLING','COMPOST') THEN weight_kg ELSE 0 END), 0) FROM collection_logs`).Scan(&totalKg, &recycledKg); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	diversion := 0.0
	if totalKg > 0 {
		diversion = (recycledKg / totalKg) * 100.0
	}
	var missed int
	if err := s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM missed_pickups WHERE status = 'OPEN'`).Scan(&missed); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"totalCollectedKg":  math.Round(totalKg*10) / 10,
		"recycledKg":        math.Round(recycledKg*10) / 10,
		"diversionRatePct":  int(diversion + 0.5),
		"openMissedPickups": missed,
	})
}
