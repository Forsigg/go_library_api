package app

import (
	"net/http"

	"go_library/internal/health"
)

func registerHandlers() {
	http.HandleFunc("GET /api/v1/health", health.HealthHandler())
}

func Run() error {
	s := &http.Server{
		Addr: ":8080",
	}
	registerHandlers()

	return s.ListenAndServe()
}
