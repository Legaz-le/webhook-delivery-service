package main

import (
	"context"
	"log"
	"net/http"
	"os"

	gqlhandler "github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/Legaz-le/webhook-service/graph"
	"github.com/Legaz-le/webhook-service/internal/database"
	"github.com/Legaz-le/webhook-service/internal/handler"
	"github.com/Legaz-le/webhook-service/internal/postgres"
	"github.com/Legaz-le/webhook-service/internal/queue"
	"github.com/Legaz-le/webhook-service/internal/service"
	"github.com/Legaz-le/webhook-service/internal/worker"
	"github.com/go-chi/chi/v5"
)

func main() {

	err := database.Connection()

	if err != nil {
		log.Fatal(err)
	}

	defer database.CloseConnection()

	pool := database.GetDB()

	endpointRepo := postgres.NewPostgresEndpointRepository(pool)
	eventRepo := postgres.NewPostgresEventRepository(pool)
	attemptRepo := postgres.NewPostgresDeliveryAttemptRepository(pool)
	endpointService := service.NewEndpointService(endpointRepo)
	eventService := service.NewEventService(eventRepo)
	attemptService := service.NewDeliveryAttemptService(attemptRepo)
	endpointHandler := handler.NewEndpointHandler(endpointService)
	eventHandler := handler.NewEventHandler(eventService, attemptService)
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "localhost:6379"
	}
	q := queue.NewRedisQueue(redisURL)
	webhookHandler := handler.NewWebhookHandler(eventService, q)

	worker := worker.NewWorker(q, eventService, endpointService, attemptService)
	go worker.Start(context.Background())

	r := chi.NewRouter()

	r.Post("/endpoints", endpointHandler.PostEndpoint)
	r.Get("/endpoints", endpointHandler.GetEndpoints)
	r.Delete("/endpoints/{id}", endpointHandler.DeleteEndpoint)
	r.Post("/webhooks/{id}", webhookHandler.ReceiveWebhook)
	gql := gqlhandler.New(graph.NewExecutableSchema(graph.Config{
		Resolvers: &graph.Resolver{
			EndpointService: endpointService,
			EventService:    eventService,
			AttemptService:  attemptService,
		},
	}))
	gql.AddTransport(transport.POST{})
	gql.AddTransport(transport.GET{})
	gql.AddTransport(transport.Options{})
	r.Handle("/query", gql)
	r.Handle("/playground", playground.Handler("GraphQL", "/query"))
	r.Get("/events", eventHandler.GetEvents)
	r.Get("/events/{id}", eventHandler.GetEvent)
	r.Get("/events/{id}/attempts", eventHandler.GetEventAttempts)

	log.Fatal(http.ListenAndServe(":8080", r))

}
