package routes

import "net/http"

func Marketplace(upstream string) (http.Handler, error) {
	return proxy(upstream, "/api/v1/marketplace")
}