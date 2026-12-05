package httpadapter

import (
	"errors"
	"net/http"
	"strconv"

	"notifications/internal/application"
)

type notificationJSON struct {
	EventID string         `json:"event_id"`
	Type    string         `json:"type"`
	Payload map[string]any `json:"payload"`
}

type notificationsResponse struct {
	Notifications []notificationJSON `json:"notifications"`
	NextCursor    string             `json:"next_cursor"`
}

func (h *Handler) getUserNotifications(w http.ResponseWriter, r *http.Request) {
	position := 0
	if cursor := r.URL.Query().Get("cursor"); cursor != "" {
		p, err := strconv.Atoi(cursor)
		if err != nil || p < 0 {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid cursor"})
			return
		}
		position = p
	}

	result, err := h.getNotifications.Execute(r.Context(), r.PathValue("id"), position)
	if err != nil && r.Context().Err() != nil {
		// The client went away or the server is shutting down: the client
		// can retry with the same cursor without losing notifications.
		writeJSON(w, http.StatusServiceUnavailable, errorResponse{Error: "request cancelled"})
		return
	}
	if errors.Is(err, application.ErrPositionOutOfRange) {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid cursor"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
		return
	}

	resp := notificationsResponse{
		Notifications: make([]notificationJSON, 0, len(result.Notifications)),
		NextCursor:    strconv.Itoa(result.NextPosition),
	}
	for _, n := range result.Notifications {
		resp.Notifications = append(resp.Notifications, notificationJSON{EventID: n.EventID, Type: n.Type, Payload: n.Payload})
	}
	writeJSON(w, http.StatusOK, resp)
}
