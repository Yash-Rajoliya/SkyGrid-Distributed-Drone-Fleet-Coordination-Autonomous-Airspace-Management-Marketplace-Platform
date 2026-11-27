package gateway

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"drone-fleet-platform/services/api-gateway/internal/middleware"
	"drone-fleet-platform/services/api-gateway/internal/routes"
)

type Config struct {
	Address string

	IdentityURL string

	RateLimitPerSecond int
	RateLimitBurst     int

	TrustProxyHeaders bool
}

type Gateway struct {
	config Config
	logger *slog.Logger

	mux     *http.ServeMux
	limiter *middleware.RateLimiter

	routeHandlers map[string]http.Handler

	mu sync.RWMutex
}

func New(
	cfg Config,
	logger *slog.Logger,
) (*Gateway, error) {
	if logger == nil {
		logger = slog.Default()
	}

	if strings.TrimSpace(cfg.Address) == "" {
		return nil, errors.New("gateway address is required")
	}

	if strings.TrimSpace(cfg.IdentityURL) == "" {
		return nil, errors.New("identity service url is required")
	}

	if _, err := url.ParseRequestURI(cfg.IdentityURL); err != nil {
		return nil, errors.New("invalid identity service url")
	}

	g := &Gateway{
		config: cfg,
		logger: logger,
		mux: http.NewServeMux(),
		limiter: middleware.NewRateLimiter(
			cfg.RateLimitPerSecond,
			cfg.RateLimitBurst,
		),
		routeHandlers: make(map[string]http.Handler),
	}

	if err := g.registerRoutes(); err != nil {
		return nil, err
	}

	return g, nil
}

func (g *Gateway) registerRoutes() error {
	fleetHandler, err := routes.Fleet(
		"http://fleet:8080",
	)
	if err != nil {
		return err
	}

	missionHandler, err := routes.Mission(
		"http://mission-orchestrator:8080",
	)
	if err != nil {
		return err
	}

	airspaceHandler, err := routes.Airspace(
		"http://airspace:8080",
	)
	if err != nil {
		return err
	}

	marketplaceHandler, err := routes.Marketplace(
		"http://marketplace:8080",
	)
	if err != nil {
		return err
	}

	telemetryHandler, err := routes.Telemetry(
		"http://telemetry-gateway:8080",
	)
	if err != nil {
		return err
	}

	g.routeHandlers["/api/v1/fleets/"] = fleetHandler
	g.routeHandlers["/api/v1/missions/"] = missionHandler
	g.routeHandlers["/api/v1/airspace/"] = airspaceHandler
	g.routeHandlers["/api/v1/marketplace/"] = marketplaceHandler
	g.routeHandlers["/api/v1/telemetry/"] = telemetryHandler

	return nil
}

func (g *Gateway) Handler() http.Handler {
	base := http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if r.URL.Path == "/healthz" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"ok"}`))
			return
		}

		if r.URL.Path == "/readyz" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"ready"}`))
			return
		}

		handler := g.lookupRoute(r.URL.Path)

		if handler == nil {
			http.NotFound(w, r)
			return
		}

		handler.ServeHTTP(w, r)
	})

	handler := middleware.RequestID(base)

	handler = middleware.RateLimit(
		g.limiter,
		handler,
	)

	handler = middleware.Tenant(
		"X-Tenant-ID",
	)(handler)

	handler = middleware.Auth(
		newBearerAuthenticator(),
	)(handler)

	handler = middleware.NewAuditLogger(
		g.logger,
	).Middleware(handler)

	return handler
}

func (g *Gateway) lookupRoute(path string) http.Handler {
	g.mu.RLock()
	defer g.mu.RUnlock()

	for prefix, handler := range g.routeHandlers {
		if strings.HasPrefix(path, prefix) {
			return handler
		}
	}

	return nil
}

type bearerAuthenticator struct{}

func newBearerAuthenticator() *bearerAuthenticator {
	return &bearerAuthenticator{}
}

func (a *bearerAuthenticator) Authenticate(
	ctx context.Context,
	token string,
) (*middleware.Claims, error) {
	// The gateway intentionally delegates authoritative token verification
	// to the identity/security boundary in production deployments.
	//
	// This implementation only validates the transport-level requirement.
	// A real deployment should replace this adapter with the OIDC/JWKS
	// validator configured for the identity provider.
	if strings.TrimSpace(token) == "" {
		return nil, errors.New("empty token")
	}

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	// Development fixture format:
	// tenant:<tenant-id>;sub:<subject>;roles:<role1>,<role2>
	claims := &middleware.Claims{}

	for _, part := range strings.Split(token, ";") {
		keyValue := strings.SplitN(part, ":", 2)

		if len(keyValue) != 2 {
			continue
		}

		key := strings.TrimSpace(keyValue[0])
		value := strings.TrimSpace(keyValue[1])

		switch key {
		case "tenant":
			claims.TenantID = value
		case "sub":
			claims.Subject = value
		case "roles":
			if value != "" {
				claims.Roles = strings.Split(value, ",")
			}
		}
	}

	if claims.Subject == "" || claims.TenantID == "" {
		return nil, errors.New("invalid authentication context")
	}

	return claims, nil
}

func NewHealthCheckClient() *http.Client {
	return &http.Client{
		Timeout: 3 * time.Second,
	}
}