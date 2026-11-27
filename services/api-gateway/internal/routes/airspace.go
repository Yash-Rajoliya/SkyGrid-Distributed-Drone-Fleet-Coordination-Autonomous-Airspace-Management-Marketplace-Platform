package routes

import "net/http"

func Airspace(upstream string) (http.Handler, error) {
	return proxy(upstream, "/api/v1/airspace")
}