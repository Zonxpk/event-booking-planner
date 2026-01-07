package routes

import (
	"net/http"

	"github.com/event-booking-planner/api/internal/handlers"
	"github.com/event-booking-planner/api/internal/middleware"
	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func Setup(eventHandler *handlers.EventHandler, bookingHandler *handlers.BookingHandler) http.Handler {
	r := chi.NewRouter()

	// Middleware
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.RequestID)
	r.Use(middleware.ContentType)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// API routes
	r.Route("/api", func(r chi.Router) {
		// Events
		r.Route("/events", func(r chi.Router) {
			r.Get("/", eventHandler.GetAll)
			r.Post("/", eventHandler.Create)
			r.Get("/{id}", eventHandler.GetByID)
			r.Put("/{id}", eventHandler.Update)
			r.Delete("/{id}", eventHandler.Delete)
		})

		// Bookings
		r.Route("/bookings", func(r chi.Router) {
			r.Get("/", bookingHandler.GetAll)
			r.Post("/", bookingHandler.Create)
			r.Get("/{id}", bookingHandler.GetByID)
			r.Patch("/{id}/cancel", bookingHandler.Cancel)
		})
	})

	return r
}
