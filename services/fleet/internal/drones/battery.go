package drones

import (
	"errors"
	"fmt"
	"time"
)

var ErrInvalidBattery = errors.New("invalid battery state")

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
	if b.DroneID == "" {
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

	if b.CycleCount < 0 {
		return fmt.Errorf("%w: cycle_count cannot be negative", ErrInvalidBattery)
	}

	if b.UpdatedAt.IsZero() {
		return fmt.Errorf("%w: updated_at is required", ErrInvalidBattery)
	}

	return nil
}

func RequiresImmediateRecovery(b BatteryState) bool {
	return b.Percentage <= 15 ||
		b.EstimatedRemaining <= 5*time.Minute
}

func RequiresReassignment(b BatteryState) bool {
	return b.Percentage <= 25 ||
		b.EstimatedRemaining <= 10*time.Minute
}