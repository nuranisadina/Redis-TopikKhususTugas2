package routes

import (
	"log/slog"

	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"

	"github.com/redis-method-tracker/internal/handlers"
	"github.com/redis-method-tracker/internal/middleware"
	"github.com/redis-method-tracker/internal/repository"
	"github.com/redis-method-tracker/internal/services"
	"github.com/redis-method-tracker/internal/tracker"
)

// Setup creates the chi router, registers all middleware, and mounts all API routes.
func Setup(redisClient *redis.Client, logger *slog.Logger) *chi.Mux {
	r := chi.NewRouter()

	// --- Tracker ---
	t := tracker.NewTracker(redisClient)

	// --- Global Middleware ---
	r.Use(middleware.RequestID)
	r.Use(middleware.Recovery(logger))
	r.Use(middleware.Logger(logger))
	r.Use(middleware.RequestTracker(t, logger))

	// --- Dependencies ---
	userRepo := repository.NewUserRepository(redisClient)
	userService := services.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService, logger)
	healthHandler := handlers.NewHealthHandler(redisClient, t, logger)

	// --- Routes ---
	r.Get("/health", healthHandler.HealthCheck)
	r.Get("/tracking/logs", healthHandler.GetTrackingLogs)

	r.Route("/users", func(r chi.Router) {
		r.Post("/", userHandler.CreateUser)
		r.Get("/", userHandler.GetAllUsers)
		r.Get("/{id}", userHandler.GetUser)
		r.Delete("/{id}", userHandler.DeleteUser)
	})

	return r
}
