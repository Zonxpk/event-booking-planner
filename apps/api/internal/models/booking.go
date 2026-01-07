package models

import (
	"time"
)

type BookingStatus string

const (
	BookingStatusPending   BookingStatus = "pending"
	BookingStatusConfirmed BookingStatus = "confirmed"
	BookingStatusCancelled BookingStatus = "cancelled"
)

type Booking struct {
	ID         string        `json:"id" db:"id"`
	EventID    string        `json:"eventId" db:"event_id"`
	EventTitle string        `json:"eventTitle" db:"event_title"`
	EventDate  time.Time     `json:"eventDate" db:"event_date"`
	Tickets    int           `json:"tickets" db:"tickets"`
	TotalPrice float64       `json:"totalPrice" db:"total_price"`
	Status     BookingStatus `json:"status" db:"status"`
	CreatedAt  time.Time     `json:"createdAt" db:"created_at"`
	UpdatedAt  time.Time     `json:"updatedAt" db:"updated_at"`
}

type CreateBookingRequest struct {
	EventID string `json:"eventId" validate:"required,uuid"`
	Tickets int    `json:"tickets" validate:"required,gte=1"`
}
