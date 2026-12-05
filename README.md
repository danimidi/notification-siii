# notifications

An HTTP notification service in Go. Clients publish an event for a set of users with `POST /events`, and each user receives the notification almost in real time through long polling on `GET /users/{id}/notifications`.

Data lives in memory: there is no database and no external service, and everything is lost when the process stops.

## Run

Requires Go 1.26.

```sh
go run ./cmd/server
```

The server listens on the port in `PORT` (default `8080`). `SIGINT` or `SIGTERM` shut it down gracefully: open long-polling requests are released immediately instead of holding the shutdown for up to 30 s.

## Test

```sh
go test -race ./...
go vet ./...
gofmt -l .
```

The long-polling tests run inside [`testing/synctest`](https://pkg.go.dev/testing/synctest) bubbles, which use a fake clock. Timeouts elapse instantly and deterministically, so the whole suite runs in about a second.

## Try it

With the server running, open a request that waits for `u1`:

```sh
curl -i localhost:8080/users/u1/notifications
```

From another terminal, publish an event for `u1` and `u2`. The waiting request returns right away:

```sh
curl -i -X POST localhost:8080/events \
  -d '{"event_id":"e1","user_ids":["u1","u2"],"type":"order.shipped","payload":{"order_id":"42"}}'
```

```json
{"notifications":[{"event_id":"e1","type":"order.shipped","payload":{"order_id":"42"}}],"next_cursor":"1"}
```

Send `next_cursor` back in the next request to receive only newer notifications:

```sh
curl -i 'localhost:8080/users/u1/notifications?cursor=1'
```

If nothing arrives within 30 s, it returns `{"notifications":[],"next_cursor":"1"}`.

## API

Errors always have the body `{"error": "<message>"}`.

### `POST /events`

Creates one notification for each distinct recipient.

| Field | Type | Rules |
|-------|------|-------|
| `event_id` | string | Required. Chosen by the client and used as the idempotency key. |
| `user_ids` | array of strings | At least one, none empty. Duplicates are ignored. |
| `type` | string | Required. |
| `payload` | JSON object | Required. `null`, arrays and scalars are rejected. |

| Status | When |
|--------|------|
| `201` | New event: `{"id": "<event_id>", "notifications_created": <n>}` |
| `200` | Retry with the same `event_id` and the same content: the original response, nothing new is created |
| `400` | Malformed JSON, or a missing or invalid field |
| `409` | The `event_id` already exists with a different type, payload or set of recipients |

"Same content" ignores the order and duplicates of `user_ids`.

### `GET /users/{id}/notifications`

Returns the user's notifications after `cursor`, in creation order. Without `cursor` it starts from the user's first notification.

- If there are notifications after the cursor, it responds immediately with all of them.
- Otherwise it waits until one is created for that user or the timeout (30 s) expires. On timeout it returns an empty list and the same cursor.

| Status | When |
|--------|------|
| `200` | `{"notifications": [{"event_id", "type", "payload"}], "next_cursor": "<cursor>"}` |
| `400` | `cursor` is malformed, negative, or beyond the user's notifications |
| `503` | The wait was interrupted because the client disconnected or the server is shutting down. Retry with the same cursor. |

The cursor is opaque to clients. The timeout is set in the server code (`pollTimeout` in `cmd/server/main.go`) and cannot be changed by clients.

The full contracts, acceptance criteria and design decisions are in [`specs/`](specs/).

## Architecture

Hexagonal: dependencies point inward, `adapters → application → domain`, and `cmd/server` wires the pieces together.

```mermaid
flowchart LR
    client([HTTP client])

    subgraph http["internal/adapters/http"]
        handler["Handler"]
    end

    subgraph app["internal/application"]
        create["CreateEvent"]
        get["GetNotifications"]
        eventStore{{"EventStore"}}
        reader{{"NotificationReader"}}
    end

    subgraph domain["internal/domain"]
        model["Event, Notification<br/>validation, dedup, SameContent"]
    end

    subgraph memory["internal/adapters/memory"]
        store[("Store")]
    end

    client == "POST /events<br/>GET /users/#123;id#125;/notifications" ==> handler
    handler ==> create
    handler ==> get
    create --> model
    create --> eventStore
    get --> reader
    store -. implements .-> eventStore
    store -. implements .-> reader
```

| Layer | Package | Responsibility |
|-------|---------|----------------|
| Domain | `internal/domain` | `Event` and `Notification`, field validation, recipient deduplication and the "same content" rule. No dependencies. |
| Application | `internal/application` | The `CreateEvent` and `GetNotifications` use cases (idempotency, conflict detection, wait and timeout), plus the ports they need: `EventStore` and `NotificationReader`. |
| Inbound adapter | `internal/adapters/http` | Routing, JSON decoding and encoding, cursor parsing, and mapping errors to status codes. No business rules. |
| Outbound adapter | `internal/adapters/memory` | `Store` implements both ports with maps protected by a mutex. |

### Long polling

```mermaid
sequenceDiagram
    participant C as Client
    participant H as Handler
    participant G as GetNotifications
    participant S as memory.Store

    C->>H: GET /users/u1/notifications?cursor=2
    H->>G: Execute(u1, position 2)
    G->>S: NotificationsAfter(u1, 2)
    S-->>G: nothing yet, plus a wait channel for u1
    alt POST /events saves e3 for u1
        S-->>G: channel closed
        G->>S: NotificationsAfter(u1, 2)
        S-->>G: e3
        H-->>C: 200, notifications [e3], next_cursor 3
    else 30 s pass with nothing new
        H-->>C: 200, notifications [], next_cursor 2
    else client disconnects or server shuts down
        H-->>C: 503
    end
```

Key decisions:

- **Atomic idempotency.** `EventStore.SaveEvent` checks the `event_id` and stores the event with its notifications under one lock. Concurrent retries of the same event create the notifications exactly once.
- **Per-user wake-up.** The store keeps one channel per waiting user and closes it when it saves a notification for that user. Every request waiting for that user wakes up together, and other users are never woken. There is no polling loop.
- **Position cursor.** The cursor is the position in the user's notification list, which only grows. Because nothing is ever reordered or removed, a cursor never skips or repeats a notification.
- **Shutdown.** Requests inherit the signal context, so a shutdown cancels open waits, which answer `503`.

## Layout

```
cmd/server/                 main: wiring and HTTP server startup
internal/domain/            entities and business rules
internal/application/       use cases and ports
internal/adapters/http/     HTTP handlers and their tests
internal/adapters/memory/   in-memory storage
specs/                      specs with numbered acceptance criteria
```

## How it is built

Every feature starts as a spec in `specs/` with numbered acceptance criteria (`AC-01`, `AC-02`, …). Each criterion is then implemented test-first: a failing test, the minimum code to pass it, then a refactor. The spec links every criterion to the test that covers it, and the git history keeps the red and green steps as separate `test:` and `feat:` commits.

| Spec | Feature |
|------|---------|
| [`001`](specs/001-create-events.md) | `POST /events` |
| [`002`](specs/002-get-user-notifications.md) | `GET /users/{id}/notifications` with long polling |

## Limitations

- In memory only: data does not survive a restart, and nothing expires.
- No authentication: anyone can publish events and read any user's notifications.
- No limit on recipients per event or notifications per response.
