package httpadapter

import (
	"encoding/json"
	"net/http"

	"notifications/internal/application"
)

// Handler exposes the application use cases over HTTP.
type Handler struct {
	mux              *http.ServeMux
	createEvent      *application.CreateEvent
	getNotifications *application.GetNotifications
}

func NewHandler(createEvent *application.CreateEvent, getNotifications *application.GetNotifications) *Handler {
	h := &Handler{mux: http.NewServeMux(), createEvent: createEvent, getNotifications: getNotifications}
	h.mux.HandleFunc("POST /events", h.postEvents)
	h.mux.HandleFunc("GET /users/{id}/notifications", h.getUserNotifications)
	return h
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// The status is already sent; an encoding error here means the client went away.
	_ = json.NewEncoder(w).Encode(body)
}
