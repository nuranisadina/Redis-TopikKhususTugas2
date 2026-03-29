package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/redis-method-tracker/internal/models"
	"github.com/redis-method-tracker/internal/tracker"
)

// RequestTracker records every HTTP request into the tracking system (Redis Stream).
func RequestTracker(t tracker.Tracker, logger *slog.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := &trackingWriter{ResponseWriter: w, statusCode: http.StatusOK}

			next.ServeHTTP(ww, r)

			entry := &models.TrackingEntry{
				Endpoint:   r.URL.Path,
				Method:     r.Method,
				StatusCode: ww.statusCode,
				DurationMs: time.Since(start).Milliseconds(),
				Timestamp:  time.Now().UTC().Format(time.RFC3339),
				RequestID:  GetRequestID(r.Context()),
			}

			// Record asynchronously to avoid blocking the response.
			go func() {
				if err := t.Record(r.Context(), entry); err != nil {
					logger.Error("failed to record tracking entry",
						"error", err,
						"endpoint", entry.Endpoint,
						"method", entry.Method,
					)
				}
			}()
		})
	}
}

// trackingWriter wraps http.ResponseWriter to capture the status code for tracking.
type trackingWriter struct {
	http.ResponseWriter
	statusCode int
}

func (tw *trackingWriter) WriteHeader(code int) {
	tw.statusCode = code
	tw.ResponseWriter.WriteHeader(code)
}
