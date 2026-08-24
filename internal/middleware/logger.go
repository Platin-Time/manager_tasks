package middleware

import (
	"log"
	"net/http"
	"time"
)

type statusResponseWriter struct {
    ResponseWriter http.ResponseWriter
    status int
}


func LoggerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		lw := &statusResponseWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(lw.ResponseWriter, r)

		log.Printf("[%s] %s: %s (%d) | %v", r.Method, r.URL.Path, r.RemoteAddr, lw.status, time.Since(start))
	})
}