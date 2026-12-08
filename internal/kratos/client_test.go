package kratos

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetFlowEscapesID(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(`{"id":"f1"}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, srv.URL)
	if _, err := c.GetFlow(context.Background(), "login", "f1&return_to=https://evil.example", ""); err != nil {
		t.Fatal(err)
	}
	if want := "id=f1%26return_to%3Dhttps%3A%2F%2Fevil.example"; gotQuery != want {
		t.Errorf("query = %q, want %q", gotQuery, want)
	}
}

func TestAdminJSON(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		wantErr bool
	}{
		{name: "ok", status: http.StatusCreated, body: `{"id":"abc"}`},
		{name: "error body stays out of the error", status: http.StatusConflict, body: `{"error":"lerato@example.com exists"}`, wantErr: true},
		{name: "response over the cap", status: http.StatusCreated, body: `{"id":"` + strings.Repeat("a", maxResponseBytes) + `"}`, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()

			id, err := NewClient(srv.URL, srv.URL).CreateIdentity(context.Background(), "lerato@example.com", "admin")
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, want error %v", err, tt.wantErr)
			}
			if err != nil && strings.Contains(err.Error(), "@") {
				t.Errorf("error holds the response body: %q", err)
			}
			if !tt.wantErr && id != "abc" {
				t.Errorf("id = %q, want abc", id)
			}
		})
	}
}

func TestLogoutURL(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		want    string
		wantErr bool
	}{
		{
			name:   "absolute URL on our origin becomes a local path",
			status: http.StatusOK,
			body:   `{"logout_url":"https://roster.example/.ory/kratos/public/self-service/logout?token=t1"}`,
			want:   "/.ory/kratos/public/self-service/logout?token=t1",
		},
		{name: "no session", status: http.StatusUnauthorized, body: `{}`, want: ""},
		{name: "URL outside the logout path", status: http.StatusOK, body: `{"logout_url":"https://evil.example/phish"}`, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()

			got, err := NewClient(srv.URL, srv.URL).LogoutURL(context.Background(), "")
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, want error %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("LogoutURL = %q, want %q", got, tt.want)
			}
		})
	}
}
