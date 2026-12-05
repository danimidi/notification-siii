# 002 — Consultar notificaciones con long polling (GET /users/{id}/notifications)

## Estado

Implemented

## Contexto y objetivo

Un cliente quiere recibir las notificaciones de un usuario casi en tiempo real sin consultar en bucle. `GET /users/{id}/notifications` responde de inmediato si hay notificaciones pendientes. Si no hay, mantiene la petición abierta hasta que llega una o vence el timeout. Un cursor opaco marca hasta dónde leyó el cliente, para que ninguna notificación se pierda ni se repita entre peticiones.

## Fuera de alcance

- Autenticación y autorización: cualquiera puede consultar cualquier usuario, igual que en la spec 001.
- Marcar como leídas, borrar o confirmar notificaciones.
- Límite de notificaciones por respuesta.
- Que el cliente elija el timeout.
- SSE, WebSockets u otros transportes.
- Persistencia fuera del proceso y caducidad de las notificaciones.

## Contrato

**Entradas:**

| Campo | Origen | Restricciones |
|-------|--------|---------------|
| `id` | path | Id del usuario. Se acepta cualquier id, como en la spec 001. |
| `cursor` | query, opcional | El `next_cursor` de una respuesta anterior. Sin cursor, se leen todas las notificaciones del usuario desde el principio. |

**Salidas:** `200` con `{"notifications": [...], "next_cursor": "<cursor>"}`.
- Cada notificación es `{"event_id", "type", "payload"}`. Se devuelven en orden de creación y son todas las que hay después del cursor.
- Si hay notificaciones después del cursor, responde de inmediato.
- Si no hay, espera hasta que se cree una para ese usuario o venza el timeout. Al vencer el timeout devuelve `"notifications": []` y un `next_cursor` que apunta a la misma posición.
- El timeout es 30 s por defecto. Es configuración interna del servidor: el cliente no lo ve ni lo cambia.

**Errores:** `400` con `{"error": "<message>"}` si el `cursor` está mal formado o apunta más allá de las notificaciones que tiene el usuario. Responde sin esperar.

## Criterios de aceptación

| ID | Criterio | Test que lo cubre |
|----|----------|-------------------|
| AC-01 | Dado que `u1` tiene las notificaciones de `e1` y `e2`, cuando se hace `GET /users/u1/notifications` sin cursor, entonces responde `200` de inmediato con ambas en orden (`e1`, `e2`) y un `next_cursor` no vacío. | `internal/adapters/http/notifications_test.go::TestGetNotifications_WithoutCursor_ReturnsExistingNotificationsImmediately` |
| AC-02 | Dado el `next_cursor` de AC-01 y una petición esperando con él, cuando `POST /events` crea `e3` para `u1`, entonces la petición responde antes del timeout con solo `e3` y un `next_cursor` distinto del enviado. | `internal/adapters/http/notifications_test.go::TestGetNotifications_WaitingWithCursor_RespondsWhenNotificationArrives` |
| AC-03 | Dado el `next_cursor` de AC-01, cuando se crean `e3` y `e4` para `u1` sin ninguna petición abierta y después se hace `GET` con ese cursor, entonces responde de inmediato con `e3` y `e4`, sin `e1` ni `e2`. | `internal/adapters/http/notifications_test.go::TestGetNotifications_CreatedBetweenRequests_ReturnedOnceImmediately` |
| AC-04 | Dado un timeout de 100 ms y un cursor sin notificaciones posteriores, cuando se hace `GET` y no se crea nada, entonces responde `200` con `{"notifications": [], "next_cursor": <el mismo cursor>}` después de al menos 100 ms. | `internal/adapters/http/notifications_test.go::TestGetNotifications_TimeoutWithoutNewNotifications_ReturnsEmptyListAndSameCursor` |
| AC-05 | Dado un timeout de 100 ms, `u1` sin notificaciones y una petición sin cursor, cuando vence el timeout, entonces responde `200` con `[]` y un `next_cursor`. Si después se crea `e1` para `u1`, un `GET` con ese cursor devuelve `e1`. | `internal/adapters/http/notifications_test.go::TestGetNotifications_UserWithoutNotifications_TimeoutCursorFindsLaterOnes` |
| AC-06 | Dada una petición de `u1` esperando con timeout de 100 ms, cuando `POST /events` crea una notificación solo para `u2`, entonces la petición de `u1` responde `[]` al vencer el timeout. | `internal/adapters/http/notifications_test.go::TestGetNotifications_NotificationForAnotherUser_DoesNotWakeRequest` |
| AC-07 | Dado `cursor=abc`, cuando se hace `GET /users/u1/notifications`, entonces responde `400` con `{"error": ...}` sin esperar el timeout. | `internal/adapters/http/notifications_test.go::TestGetNotifications_MalformedCursor_ReturnsBadRequestWithoutWaiting` |
| AC-08 | Dadas dos peticiones de `u1` esperando con el mismo cursor, cuando `POST /events` crea `e1` para `u1`, entonces ambas responden antes del timeout con `e1`. Si el cliente cancela una petición mientras espera, el handler termina antes del timeout. | `internal/adapters/http/notifications_test.go::TestGetNotifications_ConcurrentWaitersAndCancellation` |
| AC-09 | Dado que `u1` tiene 2 notificaciones, cuando se hace `GET /users/u1/notifications?cursor=3`, entonces responde `400` con `{"error": ...}` sin esperar el timeout. Con `cursor=2` (igual al total) es válido y espera. | `internal/adapters/http/notifications_test.go::TestGetNotifications_CursorBeyondEnd_ReturnsBadRequestWithoutWaiting` |

## Decisiones de diseño

- **Decisión:** el cursor es la posición en la lista de notificaciones del usuario, codificada como string. La lista solo crece, así que la posición nunca cambia de significado. **Trade-off:** un cliente podría fabricar un cursor válido. No importa mientras no haya autenticación. Un id de notificación sería más robusto, pero exige indexar.
- **Decisión:** al guardar notificaciones, el almacenamiento despierta a las peticiones que esperan por ese usuario. No hay consultas periódicas. **Trade-off:** hay más código concurrente que probar, pero no hay latencia de sondeo ni CPU gastada en bucles.
- **Decisión:** el timeout se inyecta al construir el caso de uso (`application.NewGetNotifications`), porque es una regla de la aplicación y no del transporte HTTP. `main` usa 30 s y los tests usan valores cortos. **Trade-off:** no se puede cambiar sin recompilar. Es lo pedido: una variable interna.
- **Decisión:** al apagar el servidor se cancelan las esperas abiertas para que el apagado no tarde hasta 30 s. **Trade-off:** esas peticiones reciben `503` con `{"error": ...}` en vez de una lista. El cliente reintenta con su cursor y no pierde nada.
- **Decisión:** la notificación no incluye `user_id`, porque ya está en la ruta.

## Trazabilidad AC → test

- AC-01 → `internal/adapters/http/notifications_test.go::TestGetNotifications_WithoutCursor_ReturnsExistingNotificationsImmediately`
- AC-02 → `internal/adapters/http/notifications_test.go::TestGetNotifications_WaitingWithCursor_RespondsWhenNotificationArrives`
- AC-03 → `internal/adapters/http/notifications_test.go::TestGetNotifications_CreatedBetweenRequests_ReturnedOnceImmediately`
- AC-04 → `internal/adapters/http/notifications_test.go::TestGetNotifications_TimeoutWithoutNewNotifications_ReturnsEmptyListAndSameCursor`
- AC-05 → `internal/adapters/http/notifications_test.go::TestGetNotifications_UserWithoutNotifications_TimeoutCursorFindsLaterOnes`
- AC-06 → `internal/adapters/http/notifications_test.go::TestGetNotifications_NotificationForAnotherUser_DoesNotWakeRequest`
- AC-07 → `internal/adapters/http/notifications_test.go::TestGetNotifications_MalformedCursor_ReturnsBadRequestWithoutWaiting`
- AC-08 → `internal/adapters/http/notifications_test.go::TestGetNotifications_ConcurrentWaitersAndCancellation`
- AC-09 → `internal/adapters/http/notifications_test.go::TestGetNotifications_CursorBeyondEnd_ReturnsBadRequestWithoutWaiting`
