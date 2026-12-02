package test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Gurveer1510/droppod/internal/router"
	"github.com/Gurveer1510/droppod/internal/signaling"
)

func TestHealthzEndpoint(t *testing.T) {
	r := router.NewRouter(signaling.NewServer(t.Context()))
	tests := map[string]struct {
		method         string
		body           string
		endpoint       string
		expectedStatus int
		expectBody     string
	}{
		"valid health endpoint hit": {
			method:         http.MethodGet,
			endpoint:       "/healthz",
			expectedStatus: http.StatusOK,
			expectBody:     "ok\n",
		},
		"Invalid route": {
			method:         http.MethodGet,
			endpoint:       "/unknown",
			expectedStatus: http.StatusNotFound,
			expectBody:     "404 page not found\n",
		},
		"Invalid method": {
			method:         http.MethodPost,
			endpoint:       "/healthz",
			expectedStatus: http.StatusMethodNotAllowed,
			expectBody:     "Method Not Allowed\n",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(tc.method, tc.endpoint, nil)
			rec := httptest.NewRecorder()

			r.ServeHTTP(rec, req)

			if rec.Code != tc.expectedStatus {
				t.Errorf("got status %d, want %d", rec.Code, tc.expectedStatus)
			}

			if tc.endpoint == "/healthz" && tc.method == http.MethodGet {
				if got := rec.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
					t.Errorf("Content-Type = %q, want %q", got, "text/plain; charset=utf-8")
				}
			}

			gotBody := rec.Body.String()
			if gotBody != tc.expectBody {
				t.Errorf("got body %q, want %q", gotBody, tc.expectBody)
			}
		})
	}

}
