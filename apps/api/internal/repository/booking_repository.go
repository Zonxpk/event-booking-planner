package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/event-booking-planner/api/internal/models"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type BookingRepository interface {
	GetAll(ctx context.Context) ([]models.Booking, error)
	GetByID(ctx context.Context, id string) (*models.Booking, error)
	Create(ctx context.Context, booking *models.Booking) error
	UpdateStatus(ctx context.Context, id string, status models.BookingStatus) error
}

type bookingRepository struct {
	db *sqlx.DB
}

func NewBookingRepository(db *sqlx.DB) BookingRepository {
	return &bookingRepository{db: db}
}

func (r *bookingRepository) GetAll(ctx context.Context) ([]models.Booking, error) {
	bookings := []models.Booking{}
	query := `SELECT b.*, e.title as event_title, e.date as event_date 
              FROM bookings b 
              JOIN events e ON b.event_id = e.id 
              ORDER BY b.created_at DESC`
	err := r.db.SelectContext(ctx, &bookings, query)
	return bookings, err
}

func (r *bookingRepository) GetByID(ctx context.Context, id string) (*models.Booking, error) {
	var booking models.Booking
	query := `SELECT b.*, e.title as event_title, e.date as event_date 
              FROM bookings b 
              JOIN events e ON b.event_id = e.id 
              WHERE b.id = $1`
	err := r.db.GetContext(ctx, &booking, query, id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &booking, err
}

func (r *bookingRepository) Create(ctx context.Context, booking *models.Booking) error {
	booking.ID = uuid.New().String()
	booking.Status = models.BookingStatusConfirmed
	booking.CreatedAt = time.Now()
	booking.UpdatedAt = time.Now()

	query := `INSERT INTO bookings (id, event_id, tickets, total_price, status, created_at, updated_at)
              VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := r.db.ExecContext(ctx, query,
		booking.ID, booking.EventID, booking.Tickets, booking.TotalPrice,
		booking.Status, booking.CreatedAt, booking.UpdatedAt)

	return err
}

func (r *bookingRepository) UpdateStatus(ctx context.Context, id string, status models.BookingStatus) error {
	query := `UPDATE bookings SET status = $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.ExecContext(ctx, query, status, time.Now(), id)
	return err
}
