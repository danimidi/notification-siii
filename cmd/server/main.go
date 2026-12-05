package main

import (
	"cmp"
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpadapter "notifications/internal/adapters/http"
	"notifications/internal/adapters/memory"
	"notifications/internal/application"
)

// pollTimeout is how long GET /users/{id}/notifications waits for new notifications.
const pollTimeout = 30 * time.Second

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	addr := ":" + cmp.Or(os.Getenv("PORT"), "8080")

	store := memory.NewStore()
	handler := httpadapter.NewHandler(
		application.NewCreateEvent(store),
		application.NewGetNotifications(store, pollTimeout),
	)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		// Requests inherit the signal context, so a shutdown also ends open
		// long-polling waits instead of holding the server for pollTimeout.
		BaseContext: func(net.Listener) context.Context { return ctx },
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.ListenAndServe() }()
	log.Printf("listening on %s", addr)

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
