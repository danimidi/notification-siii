package httpadapter_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"
	"time"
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

// createEvent posts an event of type "order.shipped" whose payload carries the event ID.
func createEvent(t *testing.T, handler http.Handler, eventID string, userIDs ...string) {
	t.Helper()
	ids, _ := json.Marshal(userIDs)
	body := `{"event_id":"` + eventID + `","user_ids":` + string(ids) + `,"type":"order.shipped","payload":{"order_id":"` + eventID + `"}}`
	if rec := postEvent(handler, body); rec.Code != http.StatusCreated {
		t.Fatalf("create event %s: status = %d, body = %s", eventID, rec.Code, rec.Body.String())
	}
}

func notification(eventID string) notificationJSON {
	return notificationJSON{EventID: eventID, Type: "order.shipped", Payload: map[string]any{"order_id": eventID}}
}

func getNotifications(handler http.Handler, userID, cursor string) *httptest.ResponseRecorder {
	return getNotificationsCtx(context.Background(), handler, userID, cursor)
}

func getNotificationsCtx(ctx context.Context, handler http.Handler, userID, cursor string) *httptest.ResponseRecorder {
	target := "/users/" + userID + "/notifications"
	if cursor != "" {
		target += "?cursor=" + url.QueryEscape(cursor)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, target, nil))
	return rec
}

func decodeNotifications(t *testing.T, rec *httptest.ResponseRecorder) notificationsResponse {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	var resp notificationsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
	return resp
}

// getNotificationsWithin runs the request and fails the test if it does not
// respond within limit. A stuck request is cancelled so the bubble can end.
func getNotificationsWithin(t *testing.T, limit time.Duration, handler http.Handler, userID, cursor string) *httptest.ResponseRecorder {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- getNotificationsCtx(ctx, handler, userID, cursor) }()
	select {
	case rec := <-done:
		return rec
	case <-time.After(limit):
		cancel()
		<-done
		t.Fatalf("no response after %v", limit)
		return nil
	}
}

// Tests run inside synctest bubbles: time is fake, so timeouts elapse
// instantly and "responds immediately" means no fake time has passed.

func TestGetNotifications_WithoutCursor_ReturnsExistingNotificationsImmediately(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		_, handler := newTestHandler()
		createEvent(t, handler, "e1", "u1")
		createEvent(t, handler, "e2", "u1")
		start := time.Now()

		resp := decodeNotifications(t, getNotifications(handler, "u1", ""))

		if elapsed := time.Since(start); elapsed != 0 {
			t.Errorf("responded after %v, want immediately", elapsed)
		}
		if want := []notificationJSON{notification("e1"), notification("e2")}; !reflect.DeepEqual(resp.Notifications, want) {
			t.Errorf("notifications = %+v, want %+v", resp.Notifications, want)
		}
		if resp.NextCursor == "" {
			t.Error("next_cursor is empty")
		}
	})
}

func TestGetNotifications_WaitingWithCursor_RespondsWhenNotificationArrives(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		_, handler := newTestHandler()
		createEvent(t, handler, "e1", "u1")
		createEvent(t, handler, "e2", "u1")
		cursor := decodeNotifications(t, getNotifications(handler, "u1", "")).NextCursor

		start := time.Now()
		done := make(chan *httptest.ResponseRecorder)
		go func() { done <- getNotifications(handler, "u1", cursor) }()
		synctest.Wait() // the request is now waiting
		createEvent(t, handler, "e3", "u1")
		resp := decodeNotifications(t, <-done)

		if elapsed := time.Since(start); elapsed >= testPollTimeout {
			t.Errorf("responded after %v, want before the %v timeout", elapsed, testPollTimeout)
		}
		if want := []notificationJSON{notification("e3")}; !reflect.DeepEqual(resp.Notifications, want) {
			t.Errorf("notifications = %+v, want %+v", resp.Notifications, want)
		}
		if resp.NextCursor == cursor {
			t.Errorf("next_cursor = %q, want a cursor different from the one sent", resp.NextCursor)
		}
	})
}

func TestGetNotifications_CreatedBetweenRequests_ReturnedOnceImmediately(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		_, handler := newTestHandler()
		createEvent(t, handler, "e1", "u1")
		createEvent(t, handler, "e2", "u1")
		cursor := decodeNotifications(t, getNotifications(handler, "u1", "")).NextCursor
		createEvent(t, handler, "e3", "u1")
		createEvent(t, handler, "e4", "u1")
		start := time.Now()

		resp := decodeNotifications(t, getNotifications(handler, "u1", cursor))

		if elapsed := time.Since(start); elapsed != 0 {
			t.Errorf("responded after %v, want immediately", elapsed)
		}
		if want := []notificationJSON{notification("e3"), notification("e4")}; !reflect.DeepEqual(resp.Notifications, want) {
			t.Errorf("notifications = %+v, want %+v", resp.Notifications, want)
		}
	})
}

func TestGetNotifications_TimeoutWithoutNewNotifications_ReturnsEmptyListAndSameCursor(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		_, handler := newTestHandler()
		createEvent(t, handler, "e1", "u1")
		cursor := decodeNotifications(t, getNotifications(handler, "u1", "")).NextCursor
		start := time.Now()

		rec := getNotificationsWithin(t, time.Second, handler, "u1", cursor)

		if elapsed := time.Since(start); elapsed < testPollTimeout {
			t.Errorf("responded after %v, want at least %v", elapsed, testPollTimeout)
		}
		if !strings.Contains(rec.Body.String(), `"notifications":[]`) {
			t.Errorf("body = %s, want notifications as an empty JSON list", rec.Body.String())
		}
		resp := decodeNotifications(t, rec)
		if len(resp.Notifications) != 0 || resp.NextCursor != cursor {
			t.Errorf("response = %+v, want {Notifications:[] NextCursor:%s}", resp, cursor)
		}
	})
}

func TestGetNotifications_UserWithoutNotifications_TimeoutCursorFindsLaterOnes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		_, handler := newTestHandler()

		first := decodeNotifications(t, getNotificationsWithin(t, time.Second, handler, "u1", ""))

		if len(first.Notifications) != 0 || first.NextCursor == "" {
			t.Fatalf("response = %+v, want no notifications and a next_cursor", first)
		}

		createEvent(t, handler, "e1", "u1")
		second := decodeNotifications(t, getNotifications(handler, "u1", first.NextCursor))

		if want := []notificationJSON{notification("e1")}; !reflect.DeepEqual(second.Notifications, want) {
			t.Errorf("notifications = %+v, want %+v", second.Notifications, want)
		}
	})
}

func TestGetNotifications_NotificationForAnotherUser_DoesNotWakeRequest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		_, handler := newTestHandler()
		start := time.Now()
		done := make(chan *httptest.ResponseRecorder, 1)
		go func() { done <- getNotifications(handler, "u1", "") }()
		synctest.Wait() // the request is now waiting

		createEvent(t, handler, "e1", "u2")
		resp := decodeNotifications(t, <-done)

		if elapsed := time.Since(start); elapsed < testPollTimeout {
			t.Errorf("responded after %v, want at the %v timeout", elapsed, testPollTimeout)
		}
		if len(resp.Notifications) != 0 {
			t.Errorf("notifications = %+v, want none", resp.Notifications)
		}
	})
}

func TestGetNotifications_MalformedCursor_ReturnsBadRequestWithoutWaiting(t *testing.T) {
	for _, cursor := range []string{"abc", "1.5", "-1"} {
		t.Run(cursor, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				_, handler := newTestHandler()
				start := time.Now()

				rec := getNotificationsWithin(t, time.Second, handler, "u1", cursor)

				if elapsed := time.Since(start); elapsed != 0 {
					t.Errorf("responded after %v, want immediately", elapsed)
				}
				assertBadRequest(t, rec)
			})
		})
	}
}

func TestGetNotifications_ConcurrentWaitersAndCancellation(t *testing.T) {
	t.Run("every waiter receives the notification", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			_, handler := newTestHandler()
			start := time.Now()
			done := make(chan *httptest.ResponseRecorder, 2)
			for range 2 {
				go func() { done <- getNotifications(handler, "u1", "") }()
			}
			synctest.Wait() // both requests are now waiting

			createEvent(t, handler, "e1", "u1")

			for range 2 {
				resp := decodeNotifications(t, <-done)
				if want := []notificationJSON{notification("e1")}; !reflect.DeepEqual(resp.Notifications, want) {
					t.Errorf("notifications = %+v, want %+v", resp.Notifications, want)
				}
			}
			if elapsed := time.Since(start); elapsed >= testPollTimeout {
				t.Errorf("responded after %v, want before the %v timeout", elapsed, testPollTimeout)
			}
		})
	})

	t.Run("cancelled request stops waiting", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			_, handler := newTestHandler()
			ctx, cancel := context.WithCancel(context.Background())
			start := time.Now()
			done := make(chan *httptest.ResponseRecorder, 1)
			go func() { done <- getNotificationsCtx(ctx, handler, "u1", "") }()
			synctest.Wait() // the request is now waiting

			cancel()
			rec := <-done

			if elapsed := time.Since(start); elapsed >= testPollTimeout {
				t.Errorf("handler returned after %v, want before the %v timeout", elapsed, testPollTimeout)
			}
			// Spec decision: interrupted waits answer 503 so the client retries with its cursor.
			if rec.Code != http.StatusServiceUnavailable {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
			}
		})
	})
}

func TestGetNotifications_CursorBeyondEnd_ReturnsBadRequestWithoutWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		_, handler := newTestHandler()
		createEvent(t, handler, "e1", "u1")
		createEvent(t, handler, "e2", "u1")
		start := time.Now()

		rec := getNotificationsWithin(t, time.Second, handler, "u1", "3")

		if elapsed := time.Since(start); elapsed != 0 {
			t.Errorf("responded after %v, want immediately", elapsed)
		}
		assertBadRequest(t, rec)

		start = time.Now()
		resp := decodeNotifications(t, getNotificationsWithin(t, time.Second, handler, "u1", "2"))

		if elapsed := time.Since(start); elapsed < testPollTimeout || len(resp.Notifications) != 0 {
			t.Errorf("cursor at the end: responded after %v with %+v, want an empty list at the %v timeout", elapsed, resp.Notifications, testPollTimeout)
		}
	})
}
