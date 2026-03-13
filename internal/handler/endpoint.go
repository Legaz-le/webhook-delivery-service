package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Legaz-le/webhook-service/internal/domain"
	"github.com/Legaz-le/webhook-service/internal/service"
	"github.com/go-chi/chi/v5"
)

type EndpointHandler struct {
	service *service.EndpointService
}

func NewEndpointHandler(service *service.EndpointService) *EndpointHandler {
	return &EndpointHandler{service: service}
}


func (h *EndpointHandler) GetEndpoints(w http.ResponseWriter, r *http.Request) {
	endpoint, err := h.service.GetAll(r.Context())
	
	if err != nil {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(endpoint)

}

func (h *EndpointHandler) PostEndpoint(w http.ResponseWriter, r *http.Request) {
	var endpoint domain.Endpoint
	ctx := r.Context()
	if err := json.NewDecoder(r.Body).Decode(&endpoint); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if endpoint.Name == "" || endpoint.URL == ""  {
		http.Error(w, "Missing required fields: Name, url", http.StatusBadRequest)
		return
	}
	newEndpoint, err := h.service.Create(ctx, endpoint)
	if err != nil {
		http.Error(w, "Failed to create endpoint", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(newEndpoint)
}

func (h *EndpointHandler) DeleteEndpoint(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	endpointID, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Invalid endpoint ID", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	err = h.service.Delete(ctx, endpointID)
	if err != nil {
		http.Error(w, "Endpoint not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}
