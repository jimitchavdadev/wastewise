package routing

import "testing"

func TestOptimizeCollectionRouteSelectsNearestFullBins(t *testing.T) {
	bins := []BinStop{
		{BinID: "BIN-FAR", FillPct: 90, Latitude: 37.800, Longitude: -122.450, NeedsPickup: true},
		{BinID: "BIN-LOW", FillPct: 30, Latitude: 37.775, Longitude: -122.410, NeedsPickup: false},
		{BinID: "BIN-NEAR", FillPct: 82, Latitude: 37.776, Longitude: -122.412, NeedsPickup: true},
	}

	plan := OptimizeCollectionRoute(bins, 37.774, -122.411)
	if len(plan.Stops) != 2 {
		t.Fatalf("expected 2 full bins, got %d", len(plan.Stops))
	}
	if plan.Stops[0].BinID != "BIN-NEAR" {
		t.Fatalf("expected BIN-NEAR first, got %s", plan.Stops[0].BinID)
	}
	if plan.TotalDistance <= 0 {
		t.Fatalf("expected positive total distance, got %f", plan.TotalDistance)
	}
}
