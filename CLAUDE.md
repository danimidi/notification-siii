# Principios de trabajo

## Idioma

- Escribe en inglés el código, los comentarios, los mensajes de commit y la documentación, salvo este CLAUDE.md: va en español, igual que todo lo que añadas en él.
- Escribe las specs en el mismo idioma de la descripción de la feature que te doy; mantén en inglés el código, los nombres de los tests, los mensajes de commit, el README y los identificadores (p. ej. AC-01).

## Spec primero

- Antes de construir algo no trivial, debe existir en `specs/` una spec con criterios de aceptación numerados (AC-01, AC-02...).
- Si no existe, escríbela (o ejecuta `/spec`) y consigue mi aprobación antes de escribir código.

## TDD

- Ciclo obligatorio: escribe el test, EJECÚTALO y muestra que falla; escribe el código mínimo; ejecútalo y muéstralo en verde; después refactoriza.
- Nunca des algo por terminado sin haber ejecutado los tests y mostrado la salida.

## Ambigüedad y decisiones

- Cuando algo sea ambiguo, pregúntame. No inventes requisitos.
- Explica en pocas líneas cada decisión de diseño importante y sus trade-offs.
- Prefiere la solución simple. Nada de abstracciones sin una necesidad concreta.

## Cambios y commits

- Cambios pequeños. Commits atómicos con conventional commits (`feat:`, `fix:`, `test:`, `refactor:`, `docs:`, `chore:`).
- Nunca escribas secretos en el código ni en los commits.

## Revisión de código generado por IA

- Sé crítico. Revisa concurrencia, errores ignorados, casos límite y tests que nunca podrían fallar.

## Proyecto

Servicio de notificaciones en Go con los datos en memoria, sin base de datos ni servicios externos.

### Endpoints

- `POST /events`: crea un evento que genera notificaciones.
- `GET /users/{id}/notifications`: devuelve las notificaciones de un usuario en tiempo real con long polling. La petición queda abierta hasta que llega una notificación o vence el tiempo de espera.
- El formato de los payloads, los códigos de respuesta y el timeout del long polling se definen en las specs, no aquí.

### Arquitectura hexagonal

- **Dominio**: entidades y reglas de negocio en Go puro. No importa `net/http` ni ningún adaptador.
- **Aplicación**: casos de uso y puertos, es decir, las interfaces que necesitan los casos de uso, como el almacenamiento de eventos y notificaciones o la espera de notificaciones nuevas.
- **Adaptadores de entrada**: handlers HTTP. Solo traducen HTTP ↔ casos de uso, sin lógica de negocio.
- **Adaptadores de salida**: implementación en memoria de los puertos.
- Las dependencias apuntan hacia el dominio: `adapters` → `application` → `domain`. El cableado se hace en `cmd/server`.
- Crea un puerto solo cuando haya un adaptador real o un test que lo necesite.

### Estructura

Módulo Go `notifications` (Go 1.26).

```
cmd/server/                 # main: wiring and HTTP server startup
internal/domain/            # entities and business rules
internal/application/       # use cases and ports (interfaces)
internal/adapters/http/     # inbound adapter: HTTP handlers
internal/adapters/memory/   # outbound adapter: in-memory storage
specs/                      # specs with acceptance criteria
```

- Arranca el servidor con `go run ./cmd/server`. Escucha en el puerto de la variable `PORT` (por defecto `8080`) y se apaga ordenadamente con SIGINT o SIGTERM.
- Los tests van junto al código que prueban (`*_test.go` en el mismo paquete).
- Los `.gitkeep` solo existen para versionar carpetas vacías. Bórralos cuando la carpeta tenga su primer archivo.
- No crees carpetas nuevas en `internal/` sin una necesidad concreta.

### Tests y concurrencia

- Dominio y casos de uso: tests unitarios con dobles de los puertos.
- Adaptadores HTTP: tests con `net/http/httptest`.
- El almacenamiento en memoria y el long polling son concurrentes. Protege el estado compartido, respeta la cancelación del `context` de la petición y no dejes goroutines colgadas.
- Ejecuta siempre `go test -race ./...`. Antes de dar algo por terminado, también `go vet ./...` y `gofmt`.
