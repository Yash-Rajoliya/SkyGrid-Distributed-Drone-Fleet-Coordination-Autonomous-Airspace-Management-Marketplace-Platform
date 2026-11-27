package pricing

import (
	"errors"
	"fmt"
	"math"
	"time"
)

var ErrInvalidPricingPolicy = errors.New("invalid dynamic pricing policy")

type DynamicPricingPolicy struct {
	MinimumMultiplier float64
	MaximumMultiplier float64
	TargetUtilization float64
	DemandWeight      float64
	UrgencyWeight     float64
	MaxAge            time.Duration
}

type MarketSignals struct {
	Utilization float64
	LeadTime    time.Duration
	ObservedAt  time.Time
}

type DynamicQuote struct {
	Base          Money
	Multiplier    float64
	Quoted        Money
	SignalsAt     time.Time
	ExpiresAt     time.Time
}

func ValidatePolicy(p DynamicPricingPolicy) error {
	if math.IsNaN(p.MinimumMultiplier) ||
		math.IsNaN(p.MaximumMultiplier) ||
		math.IsInf(p.MinimumMultiplier, 0) ||
		math.IsInf(p.MaximumMultiplier, 0) ||
		p.MinimumMultiplier <= 0 ||
		p.MaximumMultiplier < p.MinimumMultiplier {
		return fmt.Errorf("%w: invalid multiplier bounds", ErrInvalidPricingPolicy)
	}

	if p.TargetUtilization <= 0 || p.TargetUtilization > 1 {
		return fmt.Errorf("%w: target utilization must be in (0,1]", ErrInvalidPricingPolicy)
	}

	if p.DemandWeight < 0 || p.UrgencyWeight < 0 {
		return fmt.Errorf("%w: weights cannot be negative", ErrInvalidPricingPolicy)
	}

	if p.MaxAge <= 0 {
		return fmt.Errorf("%w: max_age must be positive", ErrInvalidPricingPolicy)
	}

	return nil
}

func Quote(
	base Money,
	policy DynamicPricingPolicy,
	signals MarketSignals,
	now time.Time,
	quoteTTL time.Duration,
) (DynamicQuote, error) {
	if err := base.Validate(); err != nil {
		return DynamicQuote{}, err
	}
	if err := ValidatePolicy(policy); err != nil {
		return DynamicQuote{}, err
	}
	if signals.ObservedAt.IsZero() ||
		signals.ObservedAt.After(now) ||
		now.Sub(signals.ObservedAt) > policy.MaxAge {
		return DynamicQuote{}, errors.New("market signals are stale or invalid")
	}
	if signals.Utilization < 0 || signals.Utilization > 1 {
		return DynamicQuote{}, errors.New("utilization must be between 0 and 1")
	}
	if quoteTTL <= 0 {
		return DynamicQuote{}, errors.New("quote TTL must be positive")
	}

	utilizationDelta := signals.Utilization - policy.TargetUtilization
	multiplier := 1 + utilizationDelta*policy.DemandWeight

	// Earlier lead time can increase urgency. Negative lead time is rejected.
	if signals.LeadTime < 0 {
		return DynamicQuote{}, errors.New("lead time cannot be negative")
	}
	if signals.LeadTime < 30*time.Minute {
		multiplier += policy.UrgencyWeight
	}

	multiplier = math.Max(
		policy.MinimumMultiplier,
		math.Min(policy.MaximumMultiplier, multiplier),
	)

	quotedFloat := float64(base.Minor) * multiplier
	if math.IsNaN(quotedFloat) ||
		math.IsInf(quotedFloat, 0) ||
		quotedFloat > float64(math.MaxInt64) {
		return DynamicQuote{}, ErrInvalidPrice
	}

	quoted := Money{
		Currency: base.Currency,
		Minor:    int64(math.Round(quotedFloat)),
	}

	return DynamicQuote{
		Base:       base,
		Multiplier: multiplier,
		Quoted:     quoted,
		SignalsAt:  signals.ObservedAt.UTC(),
		ExpiresAt:  now.Add(quoteTTL).UTC(),
	}, nil
}