package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Legaz-le/webhook-service/internal/service"
	"github.com/go-chi/chi/v5"
)

type EventHandler struct {
	eventService   *service.EventService
	attemptService *service.DeliveryAttemptService
}

func NewEventHandler(eventService *service.EventService, attemptService *service.DeliveryAttemptService) *EventHandler {
	return &EventHandler{eventService: eventService, attemptService: attemptService}
}

func (h *EventHandler) GetEvents(w http.ResponseWriter, r *http.Request) {
	event, err := h.eventService.GetAll(r.Context())

	if err != nil {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(event)
}

func (h *EventHandler) GetEvent(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	eventID, err := strconv.Atoi(id)

	if err != nil {
		http.Error(w, "Invalid event ID", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	result, err := h.eventService.GetByID(ctx, eventID)

	if err != nil {
		http.Error(w, "Event not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(result)

}

func (h *EventHandler) GetEventAttempts(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	eventID, err := strconv.Atoi(id)

	if err != nil {
		http.Error(w, "Invalid event ID", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	result, err := h.attemptService.GetByEventID(ctx, eventID)

	if err != nil {
		http.Error(w, "Event not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(result)
}
