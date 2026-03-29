package handlers

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/redis-method-tracker/internal/models"
	"github.com/redis-method-tracker/internal/tracker"
)

// HealthHandler provides the health-check endpoint.
type HealthHandler struct {
	redisClient *redis.Client
	tracker     tracker.Tracker
	logger      *slog.Logger
}

// NewHealthHandler constructs a HealthHandler.
func NewHealthHandler(redisClient *redis.Client, tracker tracker.Tracker, logger *slog.Logger) *HealthHandler {
	return &HealthHandler{
		redisClient: redisClient,
		tracker:     tracker,
		logger:      logger,
	}
}

// HealthCheck handles GET /health.
func (h *HealthHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	redisStatus := "connected"
	if err := h.redisClient.Ping(ctx).Err(); err != nil {
		redisStatus = "disconnected"
		h.logger.Error("redis health check failed", "error", err)
	}

	status := http.StatusOK
	if redisStatus != "connected" {
		status = http.StatusServiceUnavailable
	}

	writeJSON(w, status, models.APIResponse{
		Success: redisStatus == "connected",
		Message: "health check",
		Data: map[string]interface{}{
			"status":       redisStatus,
			"redis":        redisStatus,
			"timestamp":    time.Now().UTC().Format(time.RFC3339),
			"service_name": "redis-method-tracker",
		},
	})
}

// GetTrackingLogs handles GET /tracking/logs.
func (h *HealthHandler) GetTrackingLogs(w http.ResponseWriter, r *http.Request) {
	entries, err := h.tracker.GetEntries(r.Context(), 100)
	if err != nil {
		h.logger.Error("failed to get tracking logs", "error", err)
		writeJSON(w, http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "failed to retrieve tracking logs",
		})
		return
	}

	writeJSON(w, http.StatusOK, models.APIResponse{
		Success: true,
		Data:    entries,
	})
}
