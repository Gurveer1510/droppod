package test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Gurveer1510/droppod/internal/signaling"
	"github.com/coder/websocket"
)

func TestWsGracefulShutdown(t *testing.T) {
	wsServer := signaling.NewServer(t.Context())
	server := httptest.NewServer(wsServer)
	defer server.Close()

	clientCtx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	wsUrl := "ws" + strings.TrimPrefix(server.URL, "http")

	clients := make([]*websocket.Conn, 0, 2)

	for i := 0; i < 2; i++ {
		conn, _, err := websocket.Dial(clientCtx, wsUrl, nil)
		if err != nil {
			t.Fatalf("could not open a ws connection on %s: %v\n", wsUrl, err)
		}
		defer conn.CloseNow()
		clients = append(clients, conn)

		if err := conn.Write(clientCtx, websocket.MessageText, []byte("hello")); err != nil {
			t.Fatalf("client %d write: %v", i, err)
		}

		messageType, payload, err := conn.Read(clientCtx)
		if err != nil {
			t.Fatalf("client %d read: %v", i, err)
		}
		if messageType != websocket.MessageText {
			t.Fatalf("client %d: expected text message", i)
		}

		if string(payload) != "Client sent: hello" {
			t.Fatalf("client %d: unexpected reply %q", i, payload)
		}

	}

	shutdownCtx, cancelShutdown := context.WithTimeout(t.Context(), time.Second)
	defer cancelShutdown()

	if err := wsServer.Shutdown(shutdownCtx); err != nil {
		t.Fatalf("shutdown: %v", err)
	}

	for i, conn := range clients {
		_, _, err := conn.Read(clientCtx)
		if err == nil {
			t.Fatalf("client %d: expected connection to close", i)
		}

		if clientCtx.Err() != nil {
			t.Fatalf("client %d: client context expired: %v",
				i, clientCtx.Err())
		}
	}

	repeatCtx, cancelRepeat := context.WithTimeout(t.Context(), time.Second)
	defer cancelRepeat()

	if err := wsServer.Shutdown(repeatCtx); err != nil {
		t.Fatalf("repeated shutdown: %v", err)
	}
}

func TestShutdownWithoutConnections(t *testing.T) {
	wsServer := signaling.NewServer(t.Context())

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	if err := wsServer.Shutdown(ctx); err != nil {
		t.Fatalf("shutdown without connections: %v", err)
	}
}

func TestShutdownRejectsNewRequests(t *testing.T) {
	wsServer := signaling.NewServer(t.Context())

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	if err := wsServer.Shutdown(ctx); err != nil {
		t.Fatalf("shutdown: %v", err)
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ws", nil)

	wsServer.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d",
			rec.Code, http.StatusServiceUnavailable)
	}
}
