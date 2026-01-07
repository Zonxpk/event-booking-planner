package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/event-booking-planner/api/internal/models"
	"github.com/event-booking-planner/api/internal/services"
	"github.com/go-chi/chi/v5"
)

type BookingHandler struct {
	service services.BookingService
}

func NewBookingHandler(service services.BookingService) *BookingHandler {
	return &BookingHandler{service: service}
}

// GetAll godoc
// @Summary Get all bookings
// @Description Get a list of all bookings
// @Tags bookings
// @Accept json
// @Produce json
// @Success 200 {array} models.Booking
// @Router /bookings [get]
func (h *BookingHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	bookings, err := h.service.GetAll(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, bookings)
}

// GetByID godoc
// @Summary Get booking by ID
// @Description Get a single booking by its ID
// @Tags bookings
// @Accept json
// @Produce json
// @Param id path string true "Booking ID"
// @Success 200 {object} models.Booking
// @Failure 404 {object} ErrorResponse
// @Router /bookings/{id} [get]
func (h *BookingHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	booking, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, services.ErrBookingNotFound) {
			respondError(w, http.StatusNotFound, "Booking not found")
			return
		}
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, booking)
}

// Create godoc
// @Summary Create a new booking
// @Description Create a new booking for an event
// @Tags bookings
// @Accept json
// @Produce json
// @Param booking body models.CreateBookingRequest true "Booking data"
// @Success 201 {object} models.Booking
// @Failure 400 {object} ErrorResponse
// @Router /bookings [post]
func (h *BookingHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.CreateBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	booking, err := h.service.Create(r.Context(), &req)
	if err != nil {
		if errors.Is(err, services.ErrEventNotFound) {
			respondError(w, http.StatusNotFound, "Event not found")
			return
		}
		if errors.Is(err, services.ErrNotEnoughSeats) {
			respondError(w, http.StatusBadRequest, "Not enough seats available")
			return
		}
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, booking)
}

// Cancel godoc
// @Summary Cancel a booking
// @Description Cancel an existing booking
// @Tags bookings
// @Accept json
// @Produce json
// @Param id path string true "Booking ID"
// @Success 200 {object} models.Booking
// @Failure 404 {object} ErrorResponse
// @Router /bookings/{id}/cancel [patch]
func (h *BookingHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	booking, err := h.service.Cancel(r.Context(), id)
	if err != nil {
		if errors.Is(err, services.ErrBookingNotFound) {
			respondError(w, http.StatusNotFound, "Booking not found")
			return
		}
		if errors.Is(err, services.ErrBookingCancelled) {
			respondError(w, http.StatusBadRequest, "Booking already cancelled")
			return
		}
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, booking)
}
