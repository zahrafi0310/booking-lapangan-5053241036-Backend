package repository

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrCourtNotFound = errors.New("lapangan tidak ditemukan")
	ErrSlotTaken = errors.New("jadwal sudah dipesan")
	ErrNotFound = errors.New("pemesanan tidak ditemukan")
)

type Court struct {
	ID int `json:"id"`
	Name string `json:"name"`
}

type Booking struct {
	ID	int	`json:"id"`
	CourtID	int	`json:"court_id"`
	CustomerName string `json:"customer_name"`
	BookingDate string `json:"booking_date"`
	StartHour int `json:"start_hour"`
}

type Repository struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ListCourts(ctx context.Context) ([]Court, error) {
	rows, err := r.db.Query(ctx, `SELECT id, name FROM courts ORDER BY id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Court])
}

func (r* Repository) CreateBooking(ctx context.Context, b Booking) (Booking, error) {
	err := r.db.QueryRow(ctx, `INSERT INTO bookings (court_id, customer_name, booking_date, start_hour) 
	VALUES ($1, $2, $3, $4)
	RETURNING id`, b.CourtID, b.CustomerName, b.BookingDate, b.StartHour, 
).Scan(&b.ID)

var pgErr *pgconn.PgError
if errors.As(err, &pgErr) {
	switch pgErr.Code {
	case "23505":
		return Booking{}, ErrSlotTaken
	case "23503":
		return Booking{}, ErrCourtNotFound
	}
}
return b, err

}

func (r *Repository) GetBooking(ctx context.Context, id int) (Booking, error) {
	var b Booking
	err := r.db.QueryRow(ctx, `SELECT id, court_id, customer_name, booking_date::text, start_hour FROM
	bookings WHERE id = $1`, id,).Scan(&b.ID, &b.CourtID, &b.CustomerName, &b.BookingDate, &b.StartHour)

	if errors.Is(err, pgx.ErrNoRows) {
		return Booking{}, ErrNotFound
	}
	return b, err
}

