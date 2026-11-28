
package tests

import (
	"testing"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/safety-engine/internal/rules"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/safety-engine/internal/validation"
)

func TestGeofenceAndAltitudeValidation(t *testing.T) {
	bounds := rules.Bounds{
		MinX: 0, MinY: 0, MaxX: 100, MaxY: 100,
		MinAltitudeM: 10, MaxAltitudeM: 120,
	}
	ok, err := bounds.Contains(rules.Point{X: 50, Y: 50, AltitudeM: 80})
	if err != nil || !ok {
		t.Fatalf("expected point inside bounds; ok=%v err=%v", ok, err)
	}
	if err := (rules.AltitudeLimits{MinMeters: 10, MaxMeters: 120}).Validate(150); err == nil {
		t.Fatal("expected altitude violation")
	}
}

func TestRouteRejectsSpeedViolation(t *testing.T) {
	now := time.Now()
	route := validation.Route{
		RegionID: "region-a",
		Waypoints: []validation.Waypoint{
			{X: 0, Y: 0, AltitudeM: 50, ETA: now},
			{X: 1000, Y: 0, AltitudeM: 50, ETA: now.Add(time.Second)},
		},
	}
	limits := validation.RouteLimits{
		MinX: -100, MinY: -100, MaxX: 2000, MaxY: 2000,
		MinAltitudeM: 10, MaxAltitudeM: 120,
		MaxHorizontalSpeedMPS: 30, MaxVerticalSpeedMPS: 5,
	}
	if err := validation.ValidateRoute(route, limits); err == nil {
		t.Fatal("expected route speed violation")
	}
}

func TestBatteryReserve(t *testing.T) {
	if err := rules.ValidateBattery(15, 20); err == nil {
		t.Fatal("expected low battery rejection")
	}
}
