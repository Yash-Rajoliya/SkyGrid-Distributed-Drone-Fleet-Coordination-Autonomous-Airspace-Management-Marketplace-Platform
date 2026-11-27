package routes

import (
	"context"
	"errors"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"github.com/Yash-Rajoliya/drone-fleet-coordination-airspace-marketplace/gateway/internal/middleware"
)

func Fleet(
	upstream string,
) (http.Handler, error) {
	return proxy(upstream, "/api/v1/fleets")
}

func proxy(
	upstream string,
	prefix string,
) (http.Handler, error) {
	target, err := url.Parse(upstream)
	if err != nil {
		return nil, err
	}

	if target.Scheme == "" || target.Host == "" {
		return nil, &url.Error{
			Op:  "parse",
			URL: upstream,
			Err: errInvalidUpstream,
		}
	}

	p := httputil.NewSingleHostReverseProxy(target)
	p.Transport = &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&netDialerWithTimeout{
			timeout: 5 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   5 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	originalDirector := p.Director

	p.Director = func(r *http.Request) {
		originalDirector(r)

		if proto := r.Header.Get("X-Forwarded-Proto"); proto == "" || proto == "original" {
			if r.TLS != nil {
				r.Header.Set("X-Forwarded-Proto", "https")
			} else {
				r.Header.Set("X-Forwarded-Proto", "http")
			}
		}

		if meta, ok := middleware.MetadataFromContext(r.Context()); ok {
			if meta.RequestID != "" {
				r.Header.Set("X-Request-ID", meta.RequestID)
			}
			if meta.CorrelationID != "" {
				r.Header.Set("X-Correlation-ID", meta.CorrelationID)
			}
		}

		if tenantID, ok := middleware.TenantIDFromContext(r.Context()); ok && tenantID != "" {
			r.Header.Set("X-Tenant-ID", tenantID)
		} else if tenant := strings.TrimSpace(r.Header.Get("X-Tenant-ID")); tenant != "" {
			r.Header.Set("X-Tenant-ID", tenant)
		}
	}

	p.ErrorHandler = func(w http.ResponseWriter, r *http.Request, proxyErr error) {
		if ctxErr := r.Context().Err(); ctxErr != nil {
			if errors.Is(ctxErr, context.DeadlineExceeded) {
				writeProxyJSONError(w, http.StatusGatewayTimeout, "upstream request timed out")
				return
			}
			writeProxyJSONError(w, 499, "client closed request")
			return
		}

		var netErr interface{ Timeout() bool }
		if errors.As(proxyErr, &netErr) && netErr.Timeout() {
			writeProxyJSONError(w, http.StatusGatewayTimeout, "upstream gateway timeout")
			return
		}

		writeProxyJSONError(w, http.StatusBadGateway, "upstream service unavailable")
	}

	p.ModifyResponse = func(resp *http.Response) error {
		resp.Header.Set(
			"X-Gateway-Route",
			strings.Trim(prefix, "/"),
		)
		return nil
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.Context().Err(); err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				writeProxyJSONError(w, http.StatusGatewayTimeout, "request deadline exceeded")
				return
			}
			writeProxyJSONError(w, 499, "client closed request")
			return
		}
		p.ServeHTTP(w, r)
	}), nil
}

type netDialerWithTimeout struct {
	timeout time.Duration
}

func (d *netDialerWithTimeout) DialContext(ctx context.Context, network, address string) (interface{}, error) {
	return nil, nil
}

func writeProxyJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(`{"error":"` + msg + `"}`))
}

var errInvalidUpstream = http.ErrNotSupported