package tests

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/marketplace/internal/listings"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/marketplace/internal/pricing"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/marketplace/internal/reservations"
	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/services/marketplace/internal/settlement"
)

func TestListingLifecycle(t *testing.T) {
	now := time.Now().UTC()

	listing, err := listings.New(listings.CreateRequest{
		ID:             "listing-1",
		TenantID:       "tenant-1",
		ProviderID:     "provider-1",
		RegionID:       "region-1",
		Title:          "Drone inspection service",
		ServiceType:    listings.ServiceInspection,
		Currency:       "INR",
		BasePriceMinor: 250000,
	}, now)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if listing.IsBookable() {
		t.Fatal("draft listing must not be bookable")
	}

	if err := listing.Activate(now.Add(time.Minute)); err != nil {
		t.Fatalf("Activate() error = %v", err)
	}

	if !listing.IsBookable() {
		t.Fatal("active listing should be bookable")
	}

	if err := listing.Pause(now.Add(2 * time.Minute)); err != nil {
		t.Fatalf("Pause() error = %v", err)
	}

	if listing.IsBookable() {
		t.Fatal("paused listing must not be bookable")
	}
}

func TestPricingUsesMinorUnits(t *testing.T) {
	breakdown, err := pricing.Calculate(
		pricing.Money{Currency: "INR", Minor: 10000},
		1500,
		500,
		1000,
	)
	if err != nil {
		t.Fatalf("Calculate() error = %v", err)
	}

	if breakdown.Total.Minor != 11000 {
		t.Fatalf("total = %d, want 11000", breakdown.Total.Minor)
	}

	if breakdown.Total.Currency != "INR" {
		t.Fatalf("currency = %s, want INR", breakdown.Total.Currency)
	}
}

func TestDynamicPricingRejectsStaleSignals(t *testing.T) {
	now := time.Now().UTC()

	_, err := pricing.Quote(
		pricing.Money{Currency: "INR", Minor: 10000},
		pricing.DynamicPricingPolicy{
			MinimumMultiplier: 0.8,
			MaximumMultiplier: 2.0,
			TargetUtilization: 0.5,
			DemandWeight:      0.5,
			UrgencyWeight:     0.2,
			MaxAge:            time.Minute,
		},
		pricing.MarketSignals{
			Utilization: 0.9,
			LeadTime:    time.Hour,
			ObservedAt:  now.Add(-10 * time.Minute),
		},
		now,
		5*time.Minute,
	)

	if err == nil {
		t.Fatal("expected stale market signals to be rejected")
	}
}

func TestMarketplaceReservationLifecycle(t *testing.T) {
	now := time.Now().UTC()

	reservation, err := reservations.New(reservations.CreateRequest{
		TenantID:       "tenant-1",
		CustomerID:     "customer-1",
		ProviderID:     "provider-1",
		ListingID:      "listing-1",
		RegionID:       "region-1",
		StartTime:      now.Add(time.Hour),
		EndTime:        now.Add(2 * time.Hour),
		PriceMinor:     15000,
		Currency:       "INR",
		IdempotencyKey: "request-123",
	}, now)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if reservation.Status != reservations.StatusPending {
		t.Fatalf("status = %s, want PENDING", reservation.Status)
	}

	if err := reservation.Transition(
		reservations.StatusConfirmed,
		now.Add(time.Minute),
	); err != nil {
		t.Fatalf("Transition() error = %v", err)
	}

	if err := reservation.Transition(
		reservations.StatusCompleted,
		now.Add(3*time.Hour),
	); err != nil {
		t.Fatalf("Transition() to completed error = %v", err)
	}

	if err := reservation.Transition(
		reservations.StatusCancelled,
		now.Add(4*time.Hour),
	); err == nil {
		t.Fatal("completed reservation must not be cancellable")
	}
}

func TestSettlementCalculatesNetPayout(t *testing.T) {
	now := time.Now().UTC()

	s, err := settlement.New(settlement.CreateRequest{
		ID:               "settlement-1",
		TenantID:         "tenant-1",
		ProviderID:       "provider-1",
		ReservationID:    "reservation-1",
		PaymentID:        "payment-1",
		Currency:         "INR",
		GrossMinor:       10000,
		PlatformFeeMinor: 1000,
		RefundMinor:      500,
		IdempotencyKey:   "payout-1",
	}, now)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if s.NetMinor != 8500 {
		t.Fatalf("net = %d, want 8500", s.NetMinor)
	}

	if err := s.Transition(settlement.StatusProcessing, now.Add(time.Minute)); err != nil {
		t.Fatalf("Transition() error = %v", err)
	}

	if err := s.Transition(settlement.StatusPaid, now.Add(2*time.Minute)); err != nil {
		t.Fatalf("Transition() to paid error = %v", err)
	}

	if s.Status != settlement.StatusPaid {
		t.Fatalf("status = %s, want PAID", s.Status)
	}
}

func TestSettlementRejectsFeesAndRefundsAboveGross(t *testing.T) {
	_, err := settlement.New(settlement.CreateRequest{
		ID:               "settlement-2",
		TenantID:         "tenant-1",
		ProviderID:       "provider-1",
		ReservationID:    "reservation-1",
		PaymentID:        "payment-1",
		Currency:         "INR",
		GrossMinor:       10000,
		PlatformFeeMinor: 8000,
		RefundMinor:      3000,
		IdempotencyKey:   "payout-2",
	}, time.Now())

	if !errors.Is(err, settlement.ErrInvalidSettlement) {
		t.Fatalf("error = %v, want ErrInvalidSettlement", err)
	}
}

// A small compile-time check that the listing search repository contract
// can be implemented using context-aware persistence.
type searchRepositoryStub struct {
	listings []listings.Listing
}

func (s searchRepositoryStub) Search(
	ctx context.Context,
	req listings.SearchRequest,
) ([]listings.Listing, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return s.listings, nil
}

func TestSearchExcludesOtherTenantsAndInactiveListings(t *testing.T) {
	now := time.Now().UTC()

	active, err := listings.New(listings.CreateRequest{
		ID:             "listing-1",
		TenantID:       "tenant-1",
		ProviderID:     "provider-1",
		RegionID:       "region-1",
		Title:          "Inspection",
		ServiceType:    listings.ServiceInspection,
		Currency:       "INR",
		BasePriceMinor: 1000,
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := active.Activate(now); err != nil {
		t.Fatal(err)
	}

	otherTenant := active
	otherTenant.ID = "listing-2"
	otherTenant.TenantID = "tenant-2"

	draft := active
	draft.ID = "listing-3"
	draft.Status = listings.StatusDraft

	service := listings.NewSearchService(searchRepositoryStub{
		listings: []listings.Listing{active, otherTenant, draft},
	})

	result, err := service.Search(context.Background(), listings.SearchRequest{
		TenantID:  "tenant-1",
		RegionID:  "region-1",
		Currency:  "INR",
		Limit:     10,
	})
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}

	if len(result) != 1 || result[0].ID != "listing-1" {
		t.Fatalf("unexpected search results: %+v", result)
	}
}