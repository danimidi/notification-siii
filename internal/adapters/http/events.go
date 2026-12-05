package httpadapter

import (
	"encoding/json"
	"errors"
	"io"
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
	if err := decodeJSON(r.Body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid JSON body"})
		return
	}

	result, err := h.createEvent.Execute(r.Context(), application.CreateEventCommand{
		EventID: req.EventID,
		UserIDs: req.UserIDs,
		Type:    req.Type,
		Payload: req.Payload,
	})
	switch {
	case errors.Is(err, domain.ErrInvalidEvent):
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	case errors.Is(err, domain.ErrEventConflict):
		writeJSON(w, http.StatusConflict, errorResponse{Error: err.Error()})
		return
	case err != nil:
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

// decodeJSON decodes a single JSON value and rejects any data after it.
func decodeJSON(r io.Reader, v any) error {
	dec := json.NewDecoder(r)
	if err := dec.Decode(v); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return errors.New("unexpected data after JSON value")
	}
	return nil
}
