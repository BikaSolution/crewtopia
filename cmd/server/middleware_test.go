package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLimitBody(t *testing.T) {
	tests := []struct {
		name    string
		size    int
		wantErr bool
	}{
		{name: "at the cap", size: maxBodyBytes},
		{name: "over the cap", size: maxBodyBytes + 1, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var readErr error
			h := limitBody(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, readErr = io.ReadAll(r.Body)
			}))

			r := httptest.NewRequest(http.MethodPost, "/staff", strings.NewReader(strings.Repeat("a", tt.size)))
			h.ServeHTTP(httptest.NewRecorder(), r)

			if (readErr != nil) != tt.wantErr {
				t.Fatalf("read error = %v, want error %v", readErr, tt.wantErr)
			}
		})
	}
}

func TestSecurityHeaders(t *testing.T) {
	tests := []struct {
		path      string
		wantCache string
	}{
		{path: "/staff", wantCache: "no-store"},
		{path: "/static/styles.css", wantCache: ""},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			h := securityHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tt.path, nil))

			if got := w.Header().Get("Cache-Control"); got != tt.wantCache {
				t.Errorf("Cache-Control = %q, want %q", got, tt.wantCache)
			}
			csp := w.Header().Get("Content-Security-Policy")
			if strings.Contains(csp, "unsafe-inline") || strings.Contains(csp, "unsafe-eval") {
				t.Errorf("CSP allows inline code: %q", csp)
			}
		})
	}
}
