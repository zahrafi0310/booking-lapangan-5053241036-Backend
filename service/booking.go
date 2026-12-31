package service

import (
	"context"
	"errors"
	"strings"
	"time"
	"booking-lapangan/repository"
)

var ErrInvalidInput = errors.New("data tidak valid : harap cek nama, tanggal, dan jam (8-22)")

type Service struct {
	repo *repository.Repository
}

func New(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListCourts(ctx context.Context) ([]repository.Court, error) {
	return s.repo.ListCourts(ctx)
}

func (s *Service) CreateBooking(ctx context.Context, b repository.Booking) (repository.Booking, error) {
	b.CustomerName = strings.TrimSpace(b.CustomerName)
	_, dateErr := time.Parse("2006-01-02", b.BookingDate)

	if b.CustomerName == "" || dateErr != nil || b.StartHour < 8 || b.StartHour > 22 {
		return repository.Booking{}, ErrInvalidInput
	}

	return s.repo.CreateBooking(ctx, b)
}

func (s *Service) GetBooking(ctx context.Context, id int) (repository.Booking, error) {
	return s.repo.GetBooking(ctx, id)
}