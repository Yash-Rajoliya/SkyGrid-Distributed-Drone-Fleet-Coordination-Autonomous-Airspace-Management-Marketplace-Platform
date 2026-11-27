package drones

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrInvalidBattery = errors.New("invalid battery state")

const (
	minBatteryTempC = -40.0
	maxBatteryTempC = 85.0
)

type BatteryState struct {
	DroneID            string
	Percentage         float64
	Voltage            float64
	Current            float64
	TemperatureC       float64
	EstimatedRemaining time.Duration
	CycleCount         int
	Charging           bool
	UpdatedAt          time.Time
}

func ValidateBattery(b BatteryState) error {
	if strings.TrimSpace(b.DroneID) == "" {
		return fmt.Errorf("%w: drone_id is required", ErrInvalidBattery)
	}

	if b.Percentage < 0 || b.Percentage > 100 {
		return fmt.Errorf(
			"%w: percentage must be between 0 and 100",
			ErrInvalidBattery,
		)
	}

	if b.Voltage < 0 {
		return fmt.Errorf("%w: voltage cannot be negative", ErrInvalidBattery)
	}

	if b.Current < 0 {
		return fmt.Errorf("%w: current cannot be negative", ErrInvalidBattery)
	}

	if b.TemperatureC < minBatteryTempC || b.TemperatureC > maxBatteryTempC {
		return fmt.Errorf(
			"%w: temperature_c out of bounds",
			ErrInvalidBattery,
		)
	}

	if b.EstimatedRemaining < 0 {
		return fmt.Errorf(
			"%w: estimated_remaining cannot be negative",
			ErrInvalidBattery,
		)
	}

	if b.CycleCount < 0 {
		return fmt.Errorf("%w: cycle_count cannot be negative", ErrInvalidBattery)
	}

	if b.UpdatedAt.IsZero() {
		return fmt.Errorf("%w: updated_at is required", ErrInvalidBattery)
	}

	return nil
}

func IsBatteryStale(b BatteryState, now time.Time, maxAge time.Duration) bool {
	if b.UpdatedAt.IsZero() {
		return true
	}
	if maxAge <= 0 {
		return false
	}
	return now.Sub(b.UpdatedAt) > maxAge
}

func RequiresImmediateRecovery(b BatteryState) bool {
	if b.Charging {
		return false
	}
	return b.Percentage <= 15 ||
		b.EstimatedRemaining <= 5*time.Minute
}

func RequiresReassignment(b BatteryState) bool {
	if b.Charging {
		return false
	}
	return b.Percentage <= 25 ||
		b.EstimatedRemaining <= 10*time.Minute
}