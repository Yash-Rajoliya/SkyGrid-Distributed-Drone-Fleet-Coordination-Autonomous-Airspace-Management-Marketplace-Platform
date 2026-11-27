package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"drone-fleet-platform/services/api-gateway/internal/gateway"
)

func TestGatewayHealthEndpoint(t *testing.T) {
	g, err := gateway.New(
		gateway.Config{
			Address:            ":8080",
			IdentityURL:        "http://identity:8080",
			RateLimitPerSecond: 100,
			RateLimitBurst:     100,
		},
		nil,
	)
	if err != nil {
		t.Fatalf("create gateway: %v", err)
	}

	server := httptest.NewServer(g.Handler())
	defer server.Close()

	response, err := server.Client().Get(
		server.URL + "/healthz",
	)
	if err != nil {
		t.Fatalf("request health endpoint: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf(
			"expected status 200, got %d",
			response.StatusCode,
		)
	}
}

func TestGatewayRequiresAuthentication(t *testing.T) {
	g, err := gateway.New(
		gateway.Config{
			Address:            ":8080",
			IdentityURL:        "http://identity:8080",
			RateLimitPerSecond: 100,
			RateLimitBurst:     100,
		},
		nil,
	)
	if err != nil {
		t.Fatalf("create gateway: %v", err)
	}

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/fleets/123",
		nil,
	)

	recorder := httptest.NewRecorder()

	g.Handler().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf(
			"expected status 401, got %d",
			recorder.Code,
		)
	}
}

func TestGatewayRejectsCrossTenantRequest(t *testing.T) {
	g, err := gateway.New(
		gateway.Config{
			Address:            ":8080",
			IdentityURL:        "http://identity:8080",
			RateLimitPerSecond: 100,
			RateLimitBurst:     100,
		},
		nil,
	)
	if err != nil {
		t.Fatalf("create gateway: %v", err)
	}

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/fleets/123",
		nil,
	)

	request.Header.Set(
		"Authorization",
		"Bearer tenant:tenant-a;sub:user-1;roles:fleet_operator",
	)

	request.Header.Set(
		"X-Tenant-ID",
		"tenant-b",
	)

	recorder := httptest.NewRecorder()

	g.Handler().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf(
			"expected status 403, got %d",
			recorder.Code,
		)
	}
}

func TestGatewayAllowsMatchingTenant(t *testing.T) {
	g, err := gateway.New(
		gateway.Config{
			Address:            ":8080",
			IdentityURL:        "http://identity:8080",
			RateLimitPerSecond: 100,
			RateLimitBurst:     100,
		},
		nil,
	)
	if err != nil {
		t.Fatalf("create gateway: %v", err)
	}

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/fleets/123",
		nil,
	)

	request.Header.Set(
		"Authorization",
		"Bearer tenant:tenant-a;sub:user-1;roles:fleet_operator",
	)

	request.Header.Set(
		"X-Tenant-ID",
		"tenant-a",
	)

	recorder := httptest.NewRecorder()

	// The upstream is intentionally unavailable in this isolated unit test.
	// Authentication and tenant validation happen before proxy execution.
	g.Handler().ServeHTTP(recorder, request)

	if recorder.Code == http.StatusUnauthorized ||
		recorder.Code == http.StatusForbidden {
		t.Fatalf(
			"matching tenant should pass gateway security checks, got %d",
			recorder.Code,
		)
	}
}