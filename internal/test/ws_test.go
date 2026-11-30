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
	appCtx, appCancel := context.WithCancel(t.Context())
	defer appCancel()
	server := httptest.NewServer(http.HandlerFunc(signaling.NewHandler(appCtx)))
	defer server.Close()

	clientCtx, clientCancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer clientCancel()

	wsUrl := "ws" + strings.TrimPrefix(server.URL, "http")

	ws, _, err := websocket.Dial(clientCtx, wsUrl, nil)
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
			err := ws.Write(clientCtx, websocket.MessageText, []byte(tc.payload))
			if err != nil {
				t.Fatalf("write: %v\n", err)
			}

			messageType, payload, err := ws.Read(clientCtx)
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
	server := httptest.NewServer(http.HandlerFunc(signaling.NewHandler(t.Context())))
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

func TestStopApplication(t *testing.T) {
	appCtx, appCancel := context.WithCancel(t.Context())
	defer appCancel()
	server := httptest.NewServer(http.HandlerFunc(signaling.NewHandler(appCtx)))
	defer server.Close()

	clientCtx, clientCancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer clientCancel()

	wsUrl := "ws" + strings.TrimPrefix(server.URL, "http")

	ws1, _, err := websocket.Dial(clientCtx, wsUrl, nil)
	if err != nil {
		t.Fatalf("could not open a ws connection on %s: %v\n", wsUrl, err)
	}
	defer ws1.CloseNow()

	ws2, _, err := websocket.Dial(clientCtx, wsUrl, nil)
	if err != nil {
		t.Fatalf("could not open a ws connection on %s: %v\n", wsUrl, err)
	}
	defer ws2.CloseNow()

	for _, conn := range []*websocket.Conn{ws1, ws2} {
		err := conn.Write(clientCtx, websocket.MessageText, []byte("Hello"))
		if err != nil {
			t.Fatalf("write: %v", err)
			return
		}
		msgType, data, err := conn.Read(clientCtx)
		if err != nil {
			t.Fatalf("read: %v", err)
			return
		}

		if msgType != websocket.MessageText {
			t.Fatalf("message type = %v, want text", msgType)

		}

		if string(data) != "Client sent: Hello" {
			t.Errorf("wanted: %v, got: %v", "Client send: Hello", string(data))
		}

	}
	appCancel()

	for _, ws := range []*websocket.Conn{ws1, ws2} {
		_, _, err := ws.Read(clientCtx)
		if err == nil {
			t.Fatal("expected connection to close after application cancellation")
		}

		if clientCtx.Err() != nil {
			t.Fatalf("client deadline expired before closure was confirmed: %v",
				clientCtx.Err())
		}
	}
}

func TestOneClientStopped(t *testing.T) {
	appCtx, appCancel := context.WithCancel(t.Context())
	defer appCancel()

	server := httptest.NewServer(signaling.NewHandler(appCtx))
	defer server.Close()

	clientCtx, clientCancel := context.WithTimeout(t.Context(), time.Second*3)
	defer clientCancel()

	wsUrl := "ws" + strings.TrimPrefix(server.URL, "http")

	ws1, _, err := websocket.Dial(clientCtx, wsUrl, nil)
	if err != nil {
		t.Fatalf("could not open a ws connection on %s: %v\n", wsUrl, err)
	}
	defer ws1.CloseNow()
	ws2, _, err := websocket.Dial(clientCtx, wsUrl, nil)
	if err != nil {
		t.Fatalf("could not open a ws connection on %s: %v\n", wsUrl, err)
	}
	defer ws2.CloseNow()

	ws1.CloseNow()

	if err := ws2.Write(clientCtx, websocket.MessageText, []byte("still here")); err != nil {
		t.Fatalf("write: %v", err)
	}

	msgType, data, err := ws2.Read(clientCtx)
	if err != nil {
		t.Fatalf("read: %v", err)
		return
	}

	if msgType != websocket.MessageText {
		t.Fatalf("message type = %v, want text", msgType)

	}
	if string(data) != "Client sent: still here" {
		t.Errorf("wanted: Client sent: still here, got: %v", string(data))
	}

}
