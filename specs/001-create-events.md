# 001 — Crear eventos (POST /events)

## Estado

Implemented

## Contexto y objetivo

Un cliente necesita notificar algo a varios usuarios con una sola petición. `POST /events` recibe un evento y crea una notificación por cada usuario destinatario. El servicio guarda los datos en memoria. El `event_id` hace que la operación sea idempotente, así que el cliente puede reintentar sin duplicar notificaciones.

## Fuera de alcance

- Consultar notificaciones y el long polling de `GET /users/{id}/notifications` (va en otra spec).
- Autenticación y autorización.
- Validar que los usuarios existan. Se acepta cualquier id.
- Límite máximo de `user_ids`.
- Persistencia fuera del proceso y caducidad de los `event_id` procesados.

## Contrato

**Entradas:** body JSON en `POST /events`. Todos los campos son obligatorios.

| Campo | Tipo | Restricciones |
|-------|------|---------------|
| `event_id` | string | No vacío. Lo genera el cliente y es la clave de idempotencia. |
| `user_ids` | array de string | Al menos 1 elemento, ninguno vacío. Los repetidos se deduplican. |
| `type` | string | No vacío. |
| `payload` | objeto JSON | Debe ser un objeto: no `null`, array ni escalar. |

**Salidas:**
- Evento nuevo: `201` con `{"id": "<event_id>", "notifications_created": <n>}`, donde `n` es el número de usuarios distintos. Se guarda una notificación por usuario con `event_id`, `type` y `payload`.
- Reintento con el mismo `event_id` y el mismo contenido: `200` con la respuesta original. No se crean notificaciones.

**Errores:** responden con body `{"error": "<message>"}` y no crean ni modifican notificaciones.
- `400`: JSON mal formado, o un campo ausente o inválido.
- `409`: el `event_id` ya existe con un contenido distinto.

## Criterios de aceptación

| ID | Criterio | Test que lo cubre |
|----|----------|-------------------|
| AC-01 | Dado un body válido con `event_id: "e1"` y `user_ids: ["u1","u2"]`, cuando se hace `POST /events`, entonces responde `201` con `{"id":"e1","notifications_created":2}`, y `u1` y `u2` tienen cada uno una notificación con el `event_id`, el `type` y el `payload` enviados. | `internal/adapters/http/events_test.go::TestPostEvents_ValidBody_CreatesNotificationPerUser` |
| AC-02 | Dado `user_ids: ["u1","u1","u2"]`, cuando se hace `POST /events`, entonces responde `201` con `notifications_created: 2` y `u1` tiene exactamente una notificación de ese evento. | `internal/adapters/http/events_test.go::TestPostEvents_DuplicateUserIDs_CreatesOneNotificationPerUser` |
| AC-03 | Dado que `e1` ya se procesó, cuando se repite `POST /events` con el mismo body, entonces responde `200` con el mismo body que la primera vez y no se crean notificaciones nuevas. | `internal/adapters/http/events_test.go::TestPostEvents_RetryWithSameBody_ReturnsOriginalResponse` |
| AC-04 | Dado que `e1` ya se procesó, cuando se envía `e1` con un `type`, `payload` o conjunto de `user_ids` distinto, entonces responde `409` y las notificaciones existentes no cambian. | `internal/adapters/http/events_test.go::TestPostEvents_SameIDWithDifferentContent_ReturnsConflict` |
| AC-05 | Dado `user_ids` ausente, vacío (`[]`) o con un elemento `""`, cuando se hace `POST /events`, entonces responde `400` con `{"error": ...}` y no se crean notificaciones. | `internal/adapters/http/events_test.go::TestPostEvents_InvalidUserIDs_ReturnsBadRequest` |
| AC-06 | Dado `event_id` o `type` ausente o vacío, o `payload` ausente o que no es un objeto (`null`, `[]`, `"x"`), cuando se hace `POST /events`, entonces responde `400` con `{"error": ...}` y no se crean notificaciones. | `internal/adapters/http/events_test.go::TestPostEvents_InvalidEventFields_ReturnsBadRequest` |
| AC-07 | Dado un body que no es JSON válido, cuando se hace `POST /events`, entonces responde `400` con `{"error": ...}`. | `internal/adapters/http/events_test.go::TestPostEvents_MalformedJSON_ReturnsBadRequest` |
| AC-08 | Dadas 10 peticiones concurrentes idénticas con `event_id: "e1"` y `user_ids: ["u1"]`, cuando se procesan, entonces exactamente una responde `201`, las demás `200`, y `u1` tiene exactamente una notificación. | `internal/adapters/http/events_test.go::TestPostEvents_ConcurrentRetries_CreateNotificationsOnce` |

## Decisiones de diseño

- **Decisión:** "mismo contenido" compara `type`, `payload` y el conjunto deduplicado de `user_ids`, sin importar el orden ni los repetidos. **Trade-off:** un reintento con los ids reordenados no da `409`. Comparar el body byte a byte era más simple, pero rechazaría reintentos legítimos.
- **Decisión:** comprobar el `event_id` y crear las notificaciones es una sola operación atómica en el almacenamiento en memoria. **Trade-off:** las escrituras se serializan, pero sin eso dos peticiones concurrentes podrían duplicar notificaciones (AC-08).
- **Decisión:** los `event_id` procesados se guardan mientras viva el proceso. **Trade-off:** la memoria crece sin límite. La caducidad queda fuera de alcance.

## Trazabilidad AC → test

- AC-01 → `internal/adapters/http/events_test.go::TestPostEvents_ValidBody_CreatesNotificationPerUser`
- AC-02 → `internal/adapters/http/events_test.go::TestPostEvents_DuplicateUserIDs_CreatesOneNotificationPerUser`
- AC-03 → `internal/adapters/http/events_test.go::TestPostEvents_RetryWithSameBody_ReturnsOriginalResponse`
- AC-04 → `internal/adapters/http/events_test.go::TestPostEvents_SameIDWithDifferentContent_ReturnsConflict` (decisión "mismo contenido": `TestPostEvents_RetryWithReorderedUserIDs_ReturnsOriginalResponse`)
- AC-05 → `internal/adapters/http/events_test.go::TestPostEvents_InvalidUserIDs_ReturnsBadRequest`
- AC-06 → `internal/adapters/http/events_test.go::TestPostEvents_InvalidEventFields_ReturnsBadRequest`
- AC-07 → `internal/adapters/http/events_test.go::TestPostEvents_MalformedJSON_ReturnsBadRequest`
- AC-08 → `internal/adapters/http/events_test.go::TestPostEvents_ConcurrentRetries_CreateNotificationsOnce`
