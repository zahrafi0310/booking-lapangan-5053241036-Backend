package handler

import (
	"booking-lapangan/repository"
	"booking-lapangan/service"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
)

type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /courts", h.listCourts)
	mux.HandleFunc("POST /bookings", h.createBooking)
	mux.HandleFunc("GET /bookings/{id}", h.getBooking)
	return mux
}

func (h *Handler) listCourts(w http.ResponseWriter, r *http.Request) {
	courts, err := h.svc.ListCourts(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, courts)
}

func (h *Handler) createBooking(w http.ResponseWriter, r *http.Request) {
	var input repository.Booking
	if err := json.NewDecoder(r.Body).Decode(&input);
	err != nil {
		writeError(w, service.ErrInvalidInput)
		return
	}

	booking, err := h.svc.CreateBooking(r.Context(), input)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, booking)
}

func (h *Handler) getBooking(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, service.ErrInvalidInput)
		return
	}

	booking, err := h.svc.GetBooking(r.Context(), id)
	if err !=  nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, booking)
}

func writeError (w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "terjadi kesalahan di server"

	switch {
	case errors.Is(err, service.ErrInvalidInput) :
		status, message = http.StatusBadRequest, err.Error()
	case errors.Is(err, repository.ErrNotFound), errors.Is(err, repository.ErrCourtNotFound) :
		status, message = http.StatusNotFound, err.Error()
	case errors.Is(err, repository.ErrSlotTaken) :
		status, message = http.StatusConflict, err.Error()
	default:
		log.Println(err)
	}
	writeJSON(w, status, map[string]string{"error" : message})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
