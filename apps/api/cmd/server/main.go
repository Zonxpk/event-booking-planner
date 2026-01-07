package main

import (
	"log"
	"net/http"

	"github.com/event-booking-planner/api/internal/config"
	"github.com/event-booking-planner/api/internal/handlers"
	"github.com/event-booking-planner/api/internal/repository"
	"github.com/event-booking-planner/api/internal/routes"
	"github.com/event-booking-planner/api/internal/services"
	"github.com/event-booking-planner/api/pkg/database"
)

// @title Event Booking Planner API
// @version 1.0
// @description API for managing events and bookings
// @host localhost:8080
// @BasePath /api
func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize repositories
	eventRepo := repository.NewEventRepository(db)
	bookingRepo := repository.NewBookingRepository(db)

	// Initialize services
	eventService := services.NewEventService(eventRepo)
	bookingService := services.NewBookingService(bookingRepo, eventRepo)

	// Initialize handlers
	eventHandler := handlers.NewEventHandler(eventService)
	bookingHandler := handlers.NewBookingHandler(bookingService)

	// Setup routes
	router := routes.Setup(eventHandler, bookingHandler)

	// Start server
	log.Printf("Server starting on port %s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, router); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
