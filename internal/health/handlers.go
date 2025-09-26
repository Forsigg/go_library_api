package health

import (
	"log"
	"net/http"
)

func HealthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			w.WriteHeader(405)
		}
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(200)
		if _, err := w.Write([]byte("HEALTHY")); err != nil {
			log.Fatal("Cant write body in health handler")
		}
	}
}
