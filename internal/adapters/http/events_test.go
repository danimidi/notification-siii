package httpadapter_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	httpadapter "notifications/internal/adapters/http"
	"notifications/internal/adapters/memory"
	"notifications/internal/application"
	"notifications/internal/domain"
)

type eventResponse struct {
	ID                   string `json:"id"`
	NotificationsCreated int    `json:"notifications_created"`
}

// testPollTimeout is the long-polling timeout used by every test handler.
const testPollTimeout = 100 * time.Millisecond

func newTestHandler() (*memory.Store, http.Handler) {
	store := memory.NewStore()
	return store, httpadapter.NewHandler(
		application.NewCreateEvent(store),
		application.NewGetNotifications(store, testPollTimeout),
	)
}

func postEvent(handler http.Handler, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(body))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func decodeEventResponse(t *testing.T, rec *httptest.ResponseRecorder) eventResponse {
	t.Helper()
	var resp eventResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
	return resp
}

func TestPostEvents_ValidBody_CreatesNotificationPerUser(t *testing.T) {
	store, handler := newTestHandler()

	rec := postEvent(handler, `{"event_id":"e1","user_ids":["u1","u2"],"type":"order.shipped","payload":{"order_id":"42"}}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
	if resp := decodeEventResponse(t, rec); resp != (eventResponse{ID: "e1", NotificationsCreated: 2}) {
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
	store, handler := newTestHandler()

	rec := postEvent(handler, `{"event_id":"e1","user_ids":["u1","u1","u2"],"type":"order.shipped","payload":{"order_id":"42"}}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
	if resp := decodeEventResponse(t, rec); resp.NotificationsCreated != 2 {
		t.Errorf("notifications_created = %d, want 2", resp.NotificationsCreated)
	}
	if got := store.NotificationsFor("u1"); len(got) != 1 {
		t.Errorf("notifications for u1 = %d, want 1", len(got))
	}
}

func TestPostEvents_RetryWithSameBody_ReturnsOriginalResponse(t *testing.T) {
	store, handler := newTestHandler()
	body := `{"event_id":"e1","user_ids":["u1","u2"],"type":"order.shipped","payload":{"order_id":"42"}}`

	first := postEvent(handler, body)
	retry := postEvent(handler, body)

	if first.Code != http.StatusCreated {
		t.Fatalf("first status = %d, want %d", first.Code, http.StatusCreated)
	}
	if retry.Code != http.StatusOK {
		t.Fatalf("retry status = %d, want %d", retry.Code, http.StatusOK)
	}
	if got, want := decodeEventResponse(t, retry), decodeEventResponse(t, first); got != want {
		t.Errorf("retry response = %+v, want %+v", got, want)
	}
	for _, userID := range []string{"u1", "u2"} {
		if got := store.NotificationsFor(userID); len(got) != 1 {
			t.Errorf("notifications for %s = %d, want 1", userID, len(got))
		}
	}
}

func TestPostEvents_SameIDWithDifferentContent_ReturnsConflict(t *testing.T) {
	original := `{"event_id":"e1","user_ids":["u1","u2"],"type":"order.shipped","payload":{"order_id":"42"}}`
	tests := []struct {
		name string
		body string
	}{
		{"different type", `{"event_id":"e1","user_ids":["u1","u2"],"type":"order.cancelled","payload":{"order_id":"42"}}`},
		{"different payload", `{"event_id":"e1","user_ids":["u1","u2"],"type":"order.shipped","payload":{"order_id":"43"}}`},
		{"different user_ids", `{"event_id":"e1","user_ids":["u1","u3"],"type":"order.shipped","payload":{"order_id":"42"}}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, handler := newTestHandler()
			postEvent(handler, original)
			before := map[string][]domain.Notification{}
			for _, userID := range []string{"u1", "u2", "u3"} {
				before[userID] = store.NotificationsFor(userID)
			}

			rec := postEvent(handler, tt.body)

			if rec.Code != http.StatusConflict {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusConflict)
			}
			for userID, want := range before {
				if got := store.NotificationsFor(userID); !reflect.DeepEqual(got, want) {
					t.Errorf("notifications for %s = %+v, want %+v", userID, got, want)
				}
			}
		})
	}
}

// Covers the spec design decision: recipients are compared as a set.
func TestPostEvents_RetryWithReorderedUserIDs_ReturnsOriginalResponse(t *testing.T) {
	_, handler := newTestHandler()
	postEvent(handler, `{"event_id":"e1","user_ids":["u1","u2"],"type":"order.shipped","payload":{"order_id":"42"}}`)

	rec := postEvent(handler, `{"event_id":"e1","user_ids":["u2","u1","u2"],"type":"order.shipped","payload":{"order_id":"42"}}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestPostEvents_InvalidUserIDs_ReturnsBadRequest(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"missing", `{"event_id":"e1","type":"order.shipped","payload":{"order_id":"42"}}`},
		{"empty list", `{"event_id":"e1","user_ids":[],"type":"order.shipped","payload":{"order_id":"42"}}`},
		{"empty element", `{"event_id":"e1","user_ids":["u1",""],"type":"order.shipped","payload":{"order_id":"42"}}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, handler := newTestHandler()

			rec := postEvent(handler, tt.body)

			assertBadRequest(t, rec)
			for _, userID := range []string{"u1", ""} {
				if got := store.NotificationsFor(userID); len(got) != 0 {
					t.Errorf("notifications for %q = %d, want 0", userID, len(got))
				}
			}
		})
	}
}

func assertBadRequest(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	var resp struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || resp.Error == "" {
		t.Errorf("body = %q, want {\"error\": <non-empty>}", rec.Body.String())
	}
}

func TestPostEvents_InvalidEventFields_ReturnsBadRequest(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"missing event_id", `{"user_ids":["u1"],"type":"order.shipped","payload":{"order_id":"42"}}`},
		{"empty event_id", `{"event_id":"","user_ids":["u1"],"type":"order.shipped","payload":{"order_id":"42"}}`},
		{"missing type", `{"event_id":"e1","user_ids":["u1"],"payload":{"order_id":"42"}}`},
		{"empty type", `{"event_id":"e1","user_ids":["u1"],"type":"","payload":{"order_id":"42"}}`},
		{"missing payload", `{"event_id":"e1","user_ids":["u1"],"type":"order.shipped"}`},
		{"null payload", `{"event_id":"e1","user_ids":["u1"],"type":"order.shipped","payload":null}`},
		{"array payload", `{"event_id":"e1","user_ids":["u1"],"type":"order.shipped","payload":[]}`},
		{"string payload", `{"event_id":"e1","user_ids":["u1"],"type":"order.shipped","payload":"x"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, handler := newTestHandler()

			rec := postEvent(handler, tt.body)

			assertBadRequest(t, rec)
			if got := store.NotificationsFor("u1"); len(got) != 0 {
				t.Errorf("notifications for u1 = %d, want 0", len(got))
			}
		})
	}
}

func TestPostEvents_MalformedJSON_ReturnsBadRequest(t *testing.T) {
	valid := `{"event_id":"e1","user_ids":["u1"],"type":"order.shipped","payload":{"order_id":"42"}}`
	tests := []struct {
		name string
		body string
	}{
		{"not JSON", `not json`},
		{"truncated", `{"event_id":"e1","user_ids":["u1"`},
		{"trailing data", valid + ` garbage`},
		{"two objects", valid + valid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, handler := newTestHandler()

			rec := postEvent(handler, tt.body)

			assertBadRequest(t, rec)
			if got := store.NotificationsFor("u1"); len(got) != 0 {
				t.Errorf("notifications for u1 = %d, want 0", len(got))
			}
		})
	}
}

func TestPostEvents_ConcurrentRetries_CreateNotificationsOnce(t *testing.T) {
	store, handler := newTestHandler()
	body := `{"event_id":"e1","user_ids":["u1"],"type":"order.shipped","payload":{"order_id":"42"}}`
	const requests = 10

	start := make(chan struct{})
	codes := make(chan int, requests)
	var wg sync.WaitGroup
	for range requests {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			codes <- postEvent(handler, body).Code
		}()
	}
	close(start)
	wg.Wait()
	close(codes)

	count := map[int]int{}
	for code := range codes {
		count[code]++
	}
	if count[http.StatusCreated] != 1 || count[http.StatusOK] != requests-1 {
		t.Errorf("status counts = %v, want {201:1 200:%d}", count, requests-1)
	}
	if got := store.NotificationsFor("u1"); len(got) != 1 {
		t.Errorf("notifications for u1 = %d, want 1", len(got))
	}
}
