package main

import (
	"encoding/json"
	"net/http"
)

type BinStatus struct {
	BinID     string  `json:"bin_id"`
	Zone      string  `json:"zone"`
	FillPct   int     `json:"fill_pct"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	NeedsPickup bool  `json:"needs_pickup"`
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "wastewise-api"})
	})
	mux.HandleFunc("GET /api/v1/bins", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]BinStatus{
			{BinID: "BIN-101", Zone: "Downtown", FillPct: 88, Latitude: 37.779, Longitude: -122.415, NeedsPickup: true},
			{BinID: "BIN-102", Zone: "Mission", FillPct: 42, Latitude: 37.762, Longitude: -122.421, NeedsPickup: false},
		})
	})
	_ = http.ListenAndServe(":14106", mux)
}
