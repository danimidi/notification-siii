package httpadapter_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	httpadapter "notifications/internal/adapters/http"
	"notifications/internal/adapters/memory"
	"notifications/internal/application"
	"notifications/internal/domain"
)

func TestPostEvents_ValidBody_CreatesNotificationPerUser(t *testing.T) {
	store := memory.NewStore()
	handler := httpadapter.NewHandler(application.NewCreateEvent(store))

	body := `{"event_id":"e1","user_ids":["u1","u2"],"type":"order.shipped","payload":{"order_id":"42"}}`
	req := httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(body))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
	}

	var resp struct {
		ID                   string `json:"id"`
		NotificationsCreated int    `json:"notifications_created"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
	if resp.ID != "e1" || resp.NotificationsCreated != 2 {
		t.Errorf("response = %+v, want {ID:e1 NotificationsCreated:2}", resp)
	}

	for _, userID := range []string{"u1", "u2"} {
		want := []domain.Notification{{
			EventID: "e1",
			UserID:  userID,
			Type:    "order.shipped",
			Payload: map[string]any{"order_id": "42"},
		}}
		if got := store.NotificationsFor(userID); !reflect.DeepEqual(got, want) {
			t.Errorf("notifications for %s = %+v, want %+v", userID, got, want)
		}
	}
}

func TestPostEvents_DuplicateUserIDs_CreatesOneNotificationPerUser(t *testing.T) {
	store := memory.NewStore()
	handler := httpadapter.NewHandler(application.NewCreateEvent(store))

	body := `{"event_id":"e1","user_ids":["u1","u1","u2"],"type":"order.shipped","payload":{"order_id":"42"}}`
	req := httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(body))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
	}

	var resp struct {
		NotificationsCreated int `json:"notifications_created"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
	if resp.NotificationsCreated != 2 {
		t.Errorf("notifications_created = %d, want 2", resp.NotificationsCreated)
	}
	if got := store.NotificationsFor("u1"); len(got) != 1 {
		t.Errorf("notifications for u1 = %d, want 1", len(got))
	}
}
