package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Gurveer1510/droppod/internal/router"
	"github.com/Gurveer1510/droppod/internal/signaling"
)

func main() {
	if err := run(); err != nil {
		slog.Error("process_failed", "reason", err.Error())
		os.Exit(1)
	}
}
func run() error {
	cfg, err := signaling.ConfigFromEnv()
	if err != nil {
		return err
	}
	policy, err := router.PolicyFromEnv()
	if err != nil {
		return err
	}
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	if port := os.Getenv("PORT"); port != "" {
		addr = net.JoinHostPort("0.0.0.0", port)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ws := signaling.NewServerWithConfig(context.Background(), cfg)
	app := &http.Server{Addr: addr, Handler: router.WithPolicy(ws, policy), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 * 1024}
	adminAddr := os.Getenv("ADMIN_ADDR")
	if adminAddr == "" {
		adminAddr = "127.0.0.1:9090"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		json.NewEncoder(w).Encode(ws.Snapshot())
	})
	admin := &http.Server{Addr: adminAddr, Handler: mux, ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 15 * time.Second}
	errs := make(chan error, 2)
	go func() { slog.Info("listening", "address", addr); errs <- app.ListenAndServe() }()
	go func() { errs <- admin.ListenAndServe() }()
	var serveErr error
	select {
	case <-ctx.Done():
	case serveErr = <-errs:
	}
	stop()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if e := ws.Shutdown(shutdown); e != nil {
		slog.Warn("websocket_shutdown_incomplete")
	}
	if e := app.Shutdown(shutdown); e != nil {
		app.Close()
		slog.Warn("http_shutdown_incomplete")
	}
	if e := admin.Shutdown(shutdown); e != nil {
		admin.Close()
	}
	slog.Info("shutdown_complete")
	if errors.Is(serveErr, http.ErrServerClosed) {
		return nil
	}
	return serveErr
}
