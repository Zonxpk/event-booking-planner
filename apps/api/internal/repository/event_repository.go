package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/event-booking-planner/api/internal/models"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type EventRepository interface {
	GetAll(ctx context.Context) ([]models.Event, error)
	GetByID(ctx context.Context, id string) (*models.Event, error)
	Create(ctx context.Context, event *models.Event) error
	Update(ctx context.Context, event *models.Event) error
	Delete(ctx context.Context, id string) error
	UpdateAvailableSeats(ctx context.Context, id string, seats int) error
}

type eventRepository struct {
	db *sqlx.DB
}

func NewEventRepository(db *sqlx.DB) EventRepository {
	return &eventRepository{db: db}
}

func (r *eventRepository) GetAll(ctx context.Context) ([]models.Event, error) {
	events := []models.Event{}
	query := `SELECT * FROM events ORDER BY date ASC`
	err := r.db.SelectContext(ctx, &events, query)
	return events, err
}

func (r *eventRepository) GetByID(ctx context.Context, id string) (*models.Event, error) {
	var event models.Event
	query := `SELECT * FROM events WHERE id = $1`
	err := r.db.GetContext(ctx, &event, query, id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &event, err
}

func (r *eventRepository) Create(ctx context.Context, event *models.Event) error {
	event.ID = uuid.New().String()
	event.AvailableSeats = event.Capacity
	event.CreatedAt = time.Now()
	event.UpdatedAt = time.Now()

	query := `INSERT INTO events (id, title, description, date, location, price, capacity, available_seats, created_at, updated_at)
              VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	_, err := r.db.ExecContext(ctx, query,
		event.ID, event.Title, event.Description, event.Date, event.Location,
		event.Price, event.Capacity, event.AvailableSeats, event.CreatedAt, event.UpdatedAt)

	return err
}

func (r *eventRepository) Update(ctx context.Context, event *models.Event) error {
	event.UpdatedAt = time.Now()
	query := `UPDATE events SET title = $1, description = $2, date = $3, location = $4, 
              price = $5, capacity = $6, updated_at = $7 WHERE id = $8`

	_, err := r.db.ExecContext(ctx, query,
		event.Title, event.Description, event.Date, event.Location,
		event.Price, event.Capacity, event.UpdatedAt, event.ID)

	return err
}

func (r *eventRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM events WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *eventRepository) UpdateAvailableSeats(ctx context.Context, id string, seats int) error {
	query := `UPDATE events SET available_seats = available_seats + $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.ExecContext(ctx, query, seats, time.Now(), id)
	return err
}
