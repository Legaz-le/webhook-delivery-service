package worker

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/Legaz-le/webhook-service/internal/domain"
	"github.com/Legaz-le/webhook-service/internal/queue"
	"github.com/Legaz-le/webhook-service/internal/service"
)

type Worker struct {
	queue           *queue.RedisQueue
	eventService    *service.EventService
	endpointService *service.EndpointService
	attemptService  *service.DeliveryAttemptService
}

func NewWorker(queue *queue.RedisQueue, event *service.EventService, endpoint *service.EndpointService,
	attempt *service.DeliveryAttemptService) *Worker {
	return &Worker{queue: queue, eventService: event, endpointService: endpoint, attemptService: attempt}
}

func (w *Worker) Start(ctx context.Context) {
	for {
		eventID, err := w.queue.Pop(ctx)

		if err != nil {
			log.Println("error:", err)
			continue
		}

		parseID, err := strconv.Atoi(eventID)

		if err != nil {
			log.Println("error:", err)
			continue
		}

		event, err := w.eventService.GetByID(ctx, parseID)

		if err != nil {
			log.Println("error:", err)
			continue
		}

		endpoint, err := w.endpointService.GetByID(ctx, event.EndpointID)

		if err != nil {
			log.Println("error:", err)
			continue
		}

		attemptNumber := 1
		attempts, _ := w.attemptService.GetByEventID(ctx, event.ID)
		if attempts != nil {
			attemptNumber = len(attempts) + 1
		}

		var responseCode int
		var deliveryStatus string

		resp, err := http.Post(endpoint.URL, "application/json", strings.NewReader(event.Payload))
		if err != nil {
			deliveryStatus = "failed"
		} else if resp.StatusCode >= 500 {
			deliveryStatus = "failed"
			responseCode = resp.StatusCode
		} else {
			deliveryStatus = "delivered"
			responseCode = resp.StatusCode
		}

		attempt := domain.DeliveryAttempt{
			EventID:       event.ID,
			Status:        deliveryStatus,
			ResponseCode:  responseCode,
			AttemptNumber: attemptNumber,
		}

		_, err = w.attemptService.Create(ctx, attempt)
		if err != nil {
			log.Println("error saving attempt:", err)
		}

		if deliveryStatus == "failed" && attemptNumber < 3 {
			if err := w.queue.Push(ctx, event.ID); err != nil {
				log.Println("error requeueing event:", err)
			}
		} else {
			if err := w.eventService.UpdateStatus(ctx, event.ID, deliveryStatus); err != nil {
				log.Println("error updating event status:", err)
			}
		}
	}
}
