package main

import (
	"context"
	"net/http"
	"time"

	"github.com/Gurveer1510/droppod/internal/router"
)

func main() {

	appCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	server := http.Server{
		Addr:         "127.0.0.1:8080",
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
		Handler:      router.NewRouter(appCtx),
	}
	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}
}
