package tests

import (
	"testing"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/conflict-engine/internal/detection"
)

func TestDetectDroneConflict(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	a := detection.DroneTrack{
		DroneID: "drone-a", RegionID: "region-1",
		Track: []detection.TimedPosition{
			{Time: start, Position: detection.Point3D{X: 0, Y: 0, Z: 50}},
			{Time: start.Add(10 * time.Second), Position: detection.Point3D{X: 100, Y: 0, Z: 50}},
		},
	}
	b := detection.DroneTrack{
		DroneID: "drone-b", RegionID: "region-1",
		Track: []detection.TimedPosition{
			{Time: start, Position: detection.Point3D{X: 50, Y: -50, Z: 50}},
			{Time: start.Add(10 * time.Second), Position: detection.Point3D{X: 50, Y: 50, Z: 50}},
		},
	}
	conflict, err := detection.DetectDroneConflict(a, b, detection.Separation{
		HorizontalMeters: 10, VerticalMeters: 5,
	}, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if conflict == nil {
		t.Fatal("expected a conflict")
	}
	if conflict.FirstDroneID != "drone-a" || conflict.SecondDroneID != "drone-b" {
		t.Fatalf("unexpected IDs: %+v", conflict)
	}
}

func TestRestrictedZoneBoundaryCountsAsInside(t *testing.T) {
	polygon := []detection.Point2D{{X: 0, Y: 0}, {X: 10, Y: 0}, {X: 10, Y: 10}, {X: 0, Y: 10}}
	if !detection.PointInPolygon(detection.Point2D{X: 0, Y: 5}, polygon) {
		t.Fatal("boundary point should be treated as inside")
	}
}

func TestCorridorBoundaryContainment(t *testing.T) {
	corridor := detection.Corridor{
		ID:              "corridor-1",
		Centerline:      []detection.Point2D{{X: 0, Y: 0}, {X: 100, Y: 0}},
		HalfWidthMeters: 25,
		MinAltitude:     10,
		MaxAltitude:     120,
	}
	conflict, err := detection.CheckCorridorContainment(detection.Point3D{X: 50, Y: 25, Z: 60}, corridor)
	if err != nil {
		t.Fatal(err)
	}
	if conflict != nil {
		t.Fatalf("expected point on corridor boundary to be contained, got %+v", conflict)
	}
}