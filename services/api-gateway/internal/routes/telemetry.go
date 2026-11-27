package routes

import "net/http"

func Telemetry(upstream string) (http.Handler, error) {
	return proxy(upstream, "/api/v1/telemetry")
}