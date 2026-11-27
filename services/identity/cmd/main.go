package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"drone-fleet-platform/services/identity/internal/auth"
	"drone-fleet-platform/services/identity/internal/authorization"
)

func main() {
	logger := slog.New(
		slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}),
	)

	issuer := getenv("OIDC_ISSUER_URL", "https://identity.example.com")
	clientID := getenv("OIDC_CLIENT_ID", "drone-platform")
	audience := getenv("OIDC_AUDIENCE", clientID)

	oidcProvider, err := auth.NewOIDCProvider(
		context.Background(),
		issuer,
		audience,
	)
	if err != nil {
		logger.Error("failed to initialize OIDC provider", "error", err)
		os.Exit(1)
	}

	oidcValidator := auth.NewOIDCValidator(oidcProvider)

	oauthConfig := auth.OAuthConfig{
		ClientID:     clientID,
		ClientSecret: os.Getenv("OIDC_CLIENT_SECRET"),
		RedirectURL:  getenv("OIDC_REDIRECT_URL", "http://localhost:8080/callback"),
		Scopes: []string{
			"openid",
			"profile",
			"email",
		},
	}

	oauthService := auth.NewOAuthService(oauthConfig)

	mfaService := auth.NewMFAService(
		getenv("MFA_ISSUER", "Drone Fleet Platform"),
	)

	policyEngine := authorization.NewPolicyEngine()

	_ = oauthService
	_ = mfaService
	_ = policyEngine

	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	mux.HandleFunc("/readyz", func(w http.ResponseWriter, _ *http.Request) {
		if !oidcValidator.Ready() {
			http.Error(w, `{"status":"not_ready"}`, http.StatusServiceUnavailable)
			return
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	})

	server := &http.Server{
		Addr:              getenv("HTTP_ADDR", ":8080"),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	shutdownCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	go func() {
		logger.Info("identity service started", "addr", server.Addr)

		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			logger.Error("identity server stopped unexpectedly", "error", err)
			stop()
		}
	}()

	<-shutdownCtx.Done()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("identity server shutdown failed", "error", err)
		os.Exit(1)
	}

	logger.Info("identity service stopped")
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}