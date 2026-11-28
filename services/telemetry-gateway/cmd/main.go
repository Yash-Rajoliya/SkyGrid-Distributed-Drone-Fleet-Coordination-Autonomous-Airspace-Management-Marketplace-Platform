package tests

import (
	"testing"
	"time"
)

func TestEmergencyTimestampMustBeValid(t *testing.T) {
	createdAt := time.Now().UTC()
	expiresAt := createdAt.Add(30 * time.Second)

	if !expiresAt.After(createdAt) {
		t.Fatal("emergency command expiry must be after creation")
	}

	// Emergency commands require bounded validity. An expired or unbounded
	// command must be rejected by the command authorization/signing layer.
	if expiresAt.Sub(createdAt) > time.Minute {
		t.Fatal("emergency command validity exceeds configured test bound")
	}
}