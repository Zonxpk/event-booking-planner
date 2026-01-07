package services

import (
	"context"
	"errors"

	"github.com/event-booking-planner/api/internal/models"
	"github.com/event-booking-planner/api/internal/repository"
)

var (
	ErrBookingNotFound   = errors.New("booking not found")
	ErrNotEnoughSeats    = errors.New("not enough seats available")
	ErrBookingCancelled  = errors.New("booking already cancelled")
)

type BookingService interface {
	GetAll(ctx context.Context) ([]models.Booking, error)
	GetByID(ctx context.Context, id string) (*models.Booking, error)
	Create(ctx context.Context, req *models.CreateBookingRequest) (*models.Booking, error)
	Cancel(ctx context.Context, id string) (*models.Booking, error)
}

type bookingService struct {
	bookingRepo repository.BookingRepository
	eventRepo   repository.EventRepository
}

func NewBookingService(bookingRepo repository.BookingRepository, eventRepo repository.EventRepository) BookingService {
	return &bookingService{
		bookingRepo: bookingRepo,
		eventRepo:   eventRepo,
	}
}

func (s *bookingService) GetAll(ctx context.Context) ([]models.Booking, error) {
	return s.bookingRepo.GetAll(ctx)
}

func (s *bookingService) GetByID(ctx context.Context, id string) (*models.Booking, error) {
	booking, err := s.bookingRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if booking == nil {
		return nil, ErrBookingNotFound
	}
	return booking, nil
}

func (s *bookingService) Create(ctx context.Context, req *models.CreateBookingRequest) (*models.Booking, error) {
	// Get the event
	event, err := s.eventRepo.GetByID(ctx, req.EventID)
	if err != nil {
		return nil, err
	}
	if event == nil {
		return nil, ErrEventNotFound
	}

	// Check availability
	if event.AvailableSeats < req.Tickets {
		return nil, ErrNotEnoughSeats
	}

	// Create booking
	booking := &models.Booking{
		EventID:    req.EventID,
		Tickets:    req.Tickets,
		TotalPrice: event.Price * float64(req.Tickets),
		EventTitle: event.Title,
		EventDate:  event.Date,
	}

	if err := s.bookingRepo.Create(ctx, booking); err != nil {
		return nil, err
	}

	// Update available seats
	if err := s.eventRepo.UpdateAvailableSeats(ctx, req.EventID, -req.Tickets); err != nil {
		return nil, err
	}

	return booking, nil
}

func (s *bookingService) Cancel(ctx context.Context, id string) (*models.Booking, error) {
	booking, err := s.bookingRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if booking == nil {
		return nil, ErrBookingNotFound
	}

	if booking.Status == models.BookingStatusCancelled {
		return nil, ErrBookingCancelled
	}

	// Update booking status
	if err := s.bookingRepo.UpdateStatus(ctx, id, models.BookingStatusCancelled); err != nil {
		return nil, err
	}

	// Restore available seats
	if err := s.eventRepo.UpdateAvailableSeats(ctx, booking.EventID, booking.Tickets); err != nil {
		return nil, err
	}

	booking.Status = models.BookingStatusCancelled
	return booking, nil
}
