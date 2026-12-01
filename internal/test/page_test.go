package test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Gurveer1510/droppod/internal/router"
	"github.com/Gurveer1510/droppod/internal/signaling"
)

func TestPageRoutes(t *testing.T) {
	r := router.NewRouter(signaling.NewServer(t.Context()))
	for _, tc := range []struct {
		path        string
		status      int
		contentType string
		body        string
	}{
		{"/", http.StatusOK, "text/html", `<script type="module" src="./app.js"></script>`},
		{"/style.css", http.StatusOK, "text/css", "font-family: system-ui, sans-serif"},
		{"/missing.js", http.StatusNotFound, "text/plain", "404 page not found\n"},
		{"/nested/path", http.StatusNotFound, "text/plain", "404 page not found\n"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rec.Code != tc.status {
				t.Errorf("status = %d, want %d", rec.Code, tc.status)
			}
			if got := rec.Header().Get("Content-Type"); !strings.Contains(got, tc.contentType) {
				t.Errorf("Content-Type = %q, want to contain %q", got, tc.contentType)
			}
			if !strings.Contains(rec.Body.String(), tc.body) {
				t.Errorf("body does not contain %q", tc.body)
			}
		})
	}
}
