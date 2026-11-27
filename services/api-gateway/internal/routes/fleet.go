package routes

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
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
			Err:  errInvalidUpstream,
		}
	}

	p := httputil.NewSingleHostReverseProxy(target)

	originalDirector := p.Director

	p.Director = func(r *http.Request) {
		originalDirector(r)

		r.Header.Set(
			"X-Forwarded-Proto",
			"original",
		)

		if tenant := r.Header.Get("X-Tenant-ID"); tenant != "" {
			r.Header.Set("X-Tenant-ID", tenant)
		}
	}

	p.ModifyResponse = func(resp *http.Response) error {
		resp.Header.Set(
			"X-Gateway-Route",
			strings.Trim(prefix, "/"),
		)
		return nil
	}

	return p, nil
}

var errInvalidUpstream = http.ErrNotSupported