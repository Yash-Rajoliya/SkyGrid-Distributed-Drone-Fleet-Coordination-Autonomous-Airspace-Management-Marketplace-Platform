package pricing

import (
	"errors"
	"fmt"
	"strings"
)

var ErrInvalidPrice = errors.New("invalid price")

type Money struct {
	Currency string
	Minor    int64
}

func (m Money) Validate() error {
	if len(m.Currency) != 3 {
		return fmt.Errorf("%w: currency must be a three-letter code", ErrInvalidPrice)
	}
	if m.Minor < 0 {
		return fmt.Errorf("%w: amount cannot be negative", ErrInvalidPrice)
	}
	return nil
}

func NormalizeCurrency(currency string) (string, error) {
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if len(currency) != 3 {
		return "", fmt.Errorf("%w: invalid currency", ErrInvalidPrice)
	}

	for _, r := range currency {
		if r < 'A' || r > 'Z' {
			return "", fmt.Errorf("%w: invalid currency", ErrInvalidPrice)
		}
	}

	return currency, nil
}

type PriceBreakdown struct {
	Base         Money
	DemandMinor  int64
	UrgencyMinor int64
	DiscountMinor int64
	Total        Money
}

// Calculate applies explicit, integer-minor-unit adjustments. This avoids
// floating-point rounding errors in monetary calculations.
func Calculate(
	base Money,
	demandMinor int64,
	urgencyMinor int64,
	discountMinor int64,
) (PriceBreakdown, error) {
	if err := base.Validate(); err != nil {
		return PriceBreakdown{}, err
	}

	if demandMinor < 0 || urgencyMinor < 0 || discountMinor < 0 {
		return PriceBreakdown{}, fmt.Errorf("%w: adjustments cannot be negative", ErrInvalidPrice)
	}

	// Guard every addition against int64 overflow.
	if base.Minor > int64(^uint64(0)>>1)-demandMinor {
		return PriceBreakdown{}, ErrInvalidPrice
	}
	subtotal := base.Minor + demandMinor

	if subtotal > int64(^uint64(0)>>1)-urgencyMinor {
		return PriceBreakdown{}, ErrInvalidPrice
	}
	subtotal += urgencyMinor

	total := subtotal - discountMinor
	if total < 0 {
		total = 0
	}

	return PriceBreakdown{
		Base:          base,
		DemandMinor:   demandMinor,
		UrgencyMinor:  urgencyMinor,
		DiscountMinor: discountMinor,
		Total: Money{
			Currency: base.Currency,
			Minor:    total,
		},
	}, nil
}