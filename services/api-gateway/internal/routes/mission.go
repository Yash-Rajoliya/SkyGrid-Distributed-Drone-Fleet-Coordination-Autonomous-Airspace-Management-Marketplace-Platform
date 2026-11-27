package routes

import "net/http"

func Mission(upstream string) (http.Handler, error) {
	return proxy(upstream, "/api/v1/missions")
}