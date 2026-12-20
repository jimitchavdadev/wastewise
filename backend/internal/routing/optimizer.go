package routing

import "math"

type BinStop struct {
	BinID       string  `json:"bin_id"`
	Zone        string  `json:"zone"`
	Stream      string  `json:"stream"`
	FillPct     int     `json:"fill_pct"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	NeedsPickup bool    `json:"needs_pickup"`
}

type PlannedRoute struct {
	Stops         []BinStop `json:"stops"`
	TotalDistance float64   `json:"total_distance_km"`
}

func HaversineKm(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLon := (lon2 - lon1) * math.Pi / 180.0
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*math.Sin(dLon/2)*math.Sin(dLon/2)
	return R * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func OptimizeCollectionRoute(bins []BinStop, depotLat, depotLon float64) PlannedRoute {
	var pending []BinStop
	for _, b := range bins {
		if b.NeedsPickup || b.FillPct >= 75 {
			pending = append(pending, b)
		}
	}
	if len(pending) == 0 {
		return PlannedRoute{Stops: []BinStop{}, TotalDistance: 0}
	}

	used := make([]bool, len(pending))
	ordered := make([]BinStop, 0, len(pending))
	curLat, curLon := depotLat, depotLon
	totalKm := 0.0

	for step := 0; step < len(pending); step++ {
		bestIdx := -1
		bestDist := math.MaxFloat64
		for i, cand := range pending {
			if used[i] {
				continue
			}
			d := HaversineKm(curLat, curLon, cand.Latitude, cand.Longitude)
			if d < bestDist {
				bestDist = d
				bestIdx = i
			}
		}
		used[bestIdx] = true
		ordered = append(ordered, pending[bestIdx])
		totalKm += bestDist
		curLat = pending[bestIdx].Latitude
		curLon = pending[bestIdx].Longitude
	}

	return PlannedRoute{
		Stops:         ordered,
		TotalDistance: math.Round(totalKm*100) / 100,
	}
}
