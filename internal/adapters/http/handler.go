package httpadapter

import (
	"net/http"

	"notifications/internal/application"
)

// Handler exposes the application use cases over HTTP.
type Handler struct {
	createEvent *application.CreateEvent
}

func NewHandler(createEvent *application.CreateEvent) *Handler {
	return &Handler{createEvent: createEvent}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {}
