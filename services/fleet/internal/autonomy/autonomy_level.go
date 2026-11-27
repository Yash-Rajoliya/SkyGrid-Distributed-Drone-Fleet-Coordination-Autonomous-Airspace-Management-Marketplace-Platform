package autonomy

import (
	"errors"
	"fmt"
)

var ErrInvalidAutonomyLevel = errors.New("invalid autonomy level")

type Level string

const (
	Manual         Level = "MANUAL"
	SemiAutonomous Level = "SEMI_AUTONOMOUS"
	FullyAutonomous Level = "FULLY_AUTONOMOUS"
)

func Validate(level Level) error {
	switch level {
	case Manual, SemiAutonomous, FullyAutonomous:
		return nil
	default:
		return fmt.Errorf(
			"%w: %q",
			ErrInvalidAutonomyLevel,
			level,
		)
	}
}

func CanEscalate(from, to Level) bool {
	if err := Validate(from); err != nil {
		return false
	}

	if err := Validate(to); err != nil {
		return false
	}

	switch from {
	case Manual:
		return to == SemiAutonomous || to == FullyAutonomous
	case SemiAutonomous:
		return to == FullyAutonomous || to == Manual
	case FullyAutonomous:
		// Autonomous operation can always be downgraded.
		return to == SemiAutonomous || to == Manual
	default:
		return false
	}
}

func RequiresHumanSupervisor(level Level) bool {
	return level == SemiAutonomous
}

func IsAutonomous(level Level) bool {
	return level == SemiAutonomous || level == FullyAutonomous
}