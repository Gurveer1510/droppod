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

func TestPositiveWs(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(signaling.HandleWebSocket))
	defer server.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()

	wsUrl := "ws" + strings.TrimPrefix(server.URL, "http")

	ws, _, err := websocket.Dial(ctx, wsUrl, nil)
	if err != nil {
		t.Fatalf("could not open a ws connection on %s: %v\n", wsUrl, err)
	}
	defer ws.CloseNow()

	testCases := []struct {
		name    string
		payload string
		want    string
	}{
		{"first message", "Hello", "Client sent: Hello"},
		{"second message", "again", "Client sent: again"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := ws.Write(ctx, websocket.MessageText, []byte(tc.payload))
			if err != nil {
				t.Fatalf("write: %v\n", err)
			}

			messageType, payload, err := ws.Read(ctx)
			if err != nil {
				t.Fatalf("read: %v\n", err)
			}

			if messageType != websocket.MessageText {
				t.Errorf("type = %v, want text", messageType)
			}
			if string(payload) != tc.want {
				t.Errorf("body = %v, want text: %v", payload, tc.want)
			}
		})
	}

}

func TestRejectionWs(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(signaling.HandleWebSocket))
	defer server.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()

	wsUrl := "ws" + strings.TrimPrefix(server.URL, "http")

	negativeTestCases := []struct {
		name        string
		messageType websocket.MessageType
		payload     []byte
		want        websocket.StatusCode
	}{
		{"Binary payload", websocket.MessageBinary, []byte{1, 2, 3}, websocket.StatusUnsupportedData},
		{"Oversized Text", websocket.MessageText, []byte(strings.Repeat("x", 1025)), websocket.StatusMessageTooBig},
	}

	for _, tc := range negativeTestCases {
		t.Run(tc.name, func(t *testing.T) {
			ws, _, err := websocket.Dial(ctx, wsUrl, nil)
			if err != nil {
				t.Fatalf("could not open a ws connection on %s: %v\n", wsUrl, err)
			}
			defer ws.CloseNow()
			err = ws.Write(ctx, tc.messageType, []byte(tc.payload))
			if err != nil {
				t.Fatalf("write: %v\n", err)
			}

			_, _, err = ws.Read(ctx)
			if got := websocket.CloseStatus(err); got != tc.want {
				t.Fatalf("close status = %v, want %v; error: %v",
					got, tc.want, err)
			}

			if websocket.CloseStatus(err) != tc.want {
				t.Errorf("body = %v, want text", tc.want)
			}
		})
	}
}
