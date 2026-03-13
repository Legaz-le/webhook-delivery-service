package handler

import (
	"io"
	"net/http"
	"strconv"

	"github.com/Legaz-le/webhook-service/internal/domain"
	"github.com/Legaz-le/webhook-service/internal/queue"
	"github.com/Legaz-le/webhook-service/internal/service"
	"github.com/go-chi/chi/v5"
)

type WebhookHandler struct {
	eventService *service.EventService
	queue        *queue.RedisQueue
}

func NewWebhookHandler(webhook *service.EventService, q *queue.RedisQueue) *WebhookHandler {
	return &WebhookHandler{eventService: webhook, queue: q}
}

func (h *WebhookHandler) ReceiveWebhook(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	newID, err := strconv.Atoi(id)

	if err != nil {
		http.Error(w, "Invalid event ID", http.StatusBadRequest)
		return
	}

	raw, err := io.ReadAll(r.Body)

	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	event := domain.Event{
		EndpointID: newID,
		Payload:    string(raw),
		Status:     "pending",
		Type:       "webhook.received",
	}

	createdEvent, err := h.eventService.Create(ctx, event)
	if err != nil {
		http.Error(w, "Failed to store webhook", http.StatusInternalServerError)
		return
	}

	if err := h.queue.Push(ctx, createdEvent.ID); err != nil {
		http.Error(w, "Failed to queue webhook", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)

}
