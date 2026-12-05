package httpadapter

import (
	"encoding/json"
	"errors"
	"net/http"

	"notifications/internal/application"
	"notifications/internal/domain"
)

type postEventRequest struct {
	EventID string         `json:"event_id"`
	UserIDs []string       `json:"user_ids"`
	Type    string         `json:"type"`
	Payload map[string]any `json:"payload"`
}

type postEventResponse struct {
	ID                   string `json:"id"`
	NotificationsCreated int    `json:"notifications_created"`
}

func (h *Handler) postEvents(w http.ResponseWriter, r *http.Request) {
	var req postEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid JSON body"})
		return
	}

	result, err := h.createEvent.Execute(r.Context(), application.CreateEventCommand{
		EventID: req.EventID,
		UserIDs: req.UserIDs,
		Type:    req.Type,
		Payload: req.Payload,
	})
	if errors.Is(err, domain.ErrEventConflict) {
		writeJSON(w, http.StatusConflict, errorResponse{Error: err.Error()})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
		return
	}

	status := http.StatusOK
	if result.Created {
		status = http.StatusCreated
	}
	writeJSON(w, status, postEventResponse{
		ID:                   result.EventID,
		NotificationsCreated: result.NotificationsCreated,
	})
}
