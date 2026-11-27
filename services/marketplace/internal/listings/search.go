package listings

import (
	"context"
	"errors"
	"sort"
	"strings"
)

var ErrInvalidSearch = errors.New("invalid marketplace search")

type SearchRequest struct {
	TenantID    string
	RegionID    string
	Query       string
	ServiceType ServiceType
	Currency    string
	MinPriceMinor int64
	MaxPriceMinor int64
	Limit       int
}

type SearchRepository interface {
	Search(ctx context.Context, req SearchRequest) ([]Listing, error)
}

type SearchService struct {
	repository SearchRepository
}

func NewSearchService(repository SearchRepository) *SearchService {
	return &SearchService{repository: repository}
}

func (s *SearchService) Search(
	ctx context.Context,
	req SearchRequest,
) ([]Listing, error) {
	if strings.TrimSpace(req.TenantID) == "" {
		return nil, errors.New("tenant_id is required")
	}

	if strings.TrimSpace(req.RegionID) == "" {
		return nil, errors.New("region_id is required")
	}

	if req.MinPriceMinor < 0 ||
		(req.MaxPriceMinor > 0 && req.MaxPriceMinor < req.MinPriceMinor) {
		return nil, ErrInvalidSearch
	}

	if req.Limit <= 0 {
		req.Limit = 20
	}
	if req.Limit > 100 {
		req.Limit = 100
	}

	results, err := s.repository.Search(ctx, req)
	if err != nil {
		return nil, err
	}

	// Defense in depth: repositories must enforce these predicates in their
	// queries as well, especially tenant and region isolation.
	filtered := make([]Listing, 0, len(results))
	for _, listing := range results {
		if listing.TenantID != req.TenantID ||
			listing.RegionID != req.RegionID ||
			listing.Status != StatusActive {
			continue
		}

		if req.ServiceType != "" && listing.ServiceType != req.ServiceType {
			continue
		}

		if req.Currency != "" && listing.Currency != strings.ToUpper(req.Currency) {
			continue
		}

		if listing.BasePriceMinor < req.MinPriceMinor {
			continue
		}

		if req.MaxPriceMinor > 0 && listing.BasePriceMinor > req.MaxPriceMinor {
			continue
		}

		if q := strings.TrimSpace(req.Query); q != "" {
			text := strings.ToLower(listing.Title + " " + listing.Description)
			if !strings.Contains(text, strings.ToLower(q)) {
				continue
			}
		}

		filtered = append(filtered, listing)
	}

	sort.Slice(filtered, func(i, j int) bool {
		if filtered[i].BasePriceMinor == filtered[j].BasePriceMinor {
			return filtered[i].ID < filtered[j].ID
		}
		return filtered[i].BasePriceMinor < filtered[j].BasePriceMinor
	})

	if len(filtered) > req.Limit {
		filtered = filtered[:req.Limit]
	}

	return filtered, nil
}