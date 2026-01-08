package middleware

import (
	"log"
	"net/http"
	"time"
)

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Catat waktu mulai
		start := time.Now()

		// Eksekusi handler berikutnya
		next.ServeHTTP(w, r)

		// Hitung durasi eksekusi
		duration := time.Since(start)

		// Log ke console
		log.Printf("[%s] %s %s - Duration: %v",
			r.Method,
			r.URL.Path,
			r.RemoteAddr,
			duration,
		)
	})
}
