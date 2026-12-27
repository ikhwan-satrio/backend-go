package middleware

import (
	"backend-go/internal/logging"
	"net/http"
	"time"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

func RequestLogger() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := chimiddleware.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)

			status := ww.Status()
			if status == 0 {
				status = http.StatusOK
			}

			symbol, color := "✓", logging.Green
			if status >= http.StatusInternalServerError {
				symbol, color = "✗", logging.Red
			} else if status >= http.StatusBadRequest {
				symbol, color = "!", logging.Yellow
			}

			logging.HTTP.Infof(
				"%s%s%s %s %s %d %dB %s from %s",
				color, symbol, logging.Reset,
				r.Method, r.URL.RequestURI(), status, ww.BytesWritten(),
				time.Since(start).Round(time.Microsecond), r.RemoteAddr,
			)
		})
	}
}
