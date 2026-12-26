package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jimitchavdadev/wastewise/internal/routing"
)

func (s *Server) fetchBins(ctx context.Context) ([]routing.BinStop, error) {
	rows, err := s.db.Query(ctx, `SELECT bin_id, zone, stream, fill_pct, latitude, longitude, needs_pickup FROM bins ORDER BY fill_pct DESC, bin_id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []routing.BinStop{}
	for rows.Next() {
		var b routing.BinStop
		if err := rows.Scan(&b.BinID, &b.Zone, &b.Stream, &b.FillPct, &b.Latitude, &b.Longitude, &b.NeedsPickup); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func initSchemaAndSeed(ctx context.Context, db *pgxpool.Pool) error {
	_, err := db.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS bins (
			bin_id TEXT PRIMARY KEY,
			zone TEXT NOT NULL,
			stream TEXT NOT NULL,
			fill_pct INT NOT NULL CHECK (fill_pct >= 0 AND fill_pct <= 100),
			latitude DOUBLE PRECISION NOT NULL,
			longitude DOUBLE PRECISION NOT NULL,
			needs_pickup BOOLEAN NOT NULL DEFAULT FALSE
		);
		CREATE TABLE IF NOT EXISTS collection_logs (
			id SERIAL PRIMARY KEY,
			bin_id TEXT NOT NULL REFERENCES bins(bin_id) ON DELETE CASCADE,
			stream TEXT NOT NULL,
			weight_kg DOUBLE PRECISION NOT NULL,
			collected_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE TABLE IF NOT EXISTS missed_pickups (
			id SERIAL PRIMARY KEY,
			bin_id TEXT NOT NULL REFERENCES bins(bin_id) ON DELETE CASCADE,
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
	if err := db.QueryRow(ctx, `SELECT COUNT(*) FROM bins`).Scan(&cnt); err != nil {
		return err
	}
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
