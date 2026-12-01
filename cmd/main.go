package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/Gurveer1510/droppod/internal/router"
	"github.com/Gurveer1510/droppod/internal/signaling"
)

func main() {

	notifCtx, notifStop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer notifStop()

	appCtx, cancel := context.WithCancel(context.Background())
	defer cancel()

	wsServer := signaling.NewServer(appCtx)
	server := http.Server{
		Addr:         "127.0.0.1:8080",
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
		Handler:      router.NewRouter(wsServer),
	}

	serveErr := make(chan error, 1)

	go func() {
		log.Println("Server listening on:", server.Addr)
		serveErr <- server.ListenAndServe()
	}()

	select {
	case <-notifCtx.Done():
		log.Println("Shutdown signal rcvd, draining connections...")
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server failed: %v", err)
		}
	}

	notifStop()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown incomplete: %v", err)
	}

	wsServerShutdownCtx, wsServerShudownCncl := context.WithTimeout(context.Background(), 5*time.Second)
	defer wsServerShudownCncl()

	if err := wsServer.Shutdown(wsServerShutdownCtx); err != nil {
		log.Printf("WebSocket shutdown incomplete: %v", err)
	}
}
