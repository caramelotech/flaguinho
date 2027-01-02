package contenthub

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/caramelotech/flaguinho/internal/authutils"
	"github.com/caramelotech/flaguinho/internal/env"
	"github.com/caramelotech/flaguinho/internal/middlewares"
)

type ownerChecker struct{}

func (ownerChecker) IsAdmin(context.Context, string) (bool, error) { return true, nil }

func (ownerChecker) MustChangePassword(context.Context, string) (bool, error) { return false, nil }

func TestContenthubHandler(t *testing.T) {
	env.Override(env.Environment{
		SecretKey:         "secret",
		ProjectSDKSecrets: map[string]string{"checkout": "sdk"},
	})

	path := filepath.Join(t.TempDir(), "contenthub.json")
	if err := os.WriteFile(path, []byte(`{"banner":{"key":"banner"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	for route, handler := range NewContenthubHandler(NewContentHubService(NewContentHubRepository(path), noopAuditor{}), ownerChecker{}).GetRoutes() {
		mux.HandleFunc(route, handler)
	}

	token, err := authutils.CreateToken(map[string]string{"email": "admin@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	owner := &http.Cookie{Name: middlewares.SessionCookieName, Value: token}

	// The cases run in order: the last ones delete the content and break the file.
	tests := []struct {
		name, method, url, token, body string
		login                          bool
		breakFile                      bool
		want                           int
	}{
		{name: "machine write is rejected", method: "PATCH", url: "/contenthub", token: "service", body: "{", want: 401},
		{name: "invalid JSON", method: "PATCH", url: "/contenthub", body: "{", login: true, want: 400},
		{name: "key from the path", method: "GET", url: "/contenthub/banner", login: true, want: 200},
		{name: "key from the legacy query", method: "GET", url: "/contenthub/x?key=banner", login: true, want: 200},
		{name: "machine write secret does not list", method: "GET", url: "/contenthubs", token: "service", want: 401},
		{name: "list with sdk token", method: "GET", url: "/contenthubs", token: "sdk", want: 200},
		{name: "unknown key", method: "GET", url: "/contenthub/other", login: true, want: 404},
		{name: "sdk route without token", method: "GET", url: "/contenthub/sdk/banner", want: 401},
		{name: "sdk route with token", method: "GET", url: "/contenthub/sdk/banner", token: "sdk", want: 200},
		{name: "delete by path", method: "DELETE", url: "/contenthub/banner", login: true, want: 200},
		{name: "deleted", method: "GET", url: "/contenthub/banner", login: true, want: 404},
		{name: "empty list", method: "GET", url: "/contenthubs", token: "sdk", want: 200},
		{name: "storage failure is not a 404", method: "GET", url: "/contenthub/banner", login: true, breakFile: true, want: 500},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.breakFile {
				if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			req := httptest.NewRequest(tt.method, tt.url, strings.NewReader(tt.body))
			if tt.token != "" {
				req.Header.Set("Authorization", tt.token)
			}
			if tt.login {
				req.AddCookie(owner)
			}
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d (body %q)", rec.Code, tt.want, rec.Body)
			}
			if tt.method == http.MethodGet && tt.want == http.StatusOK {
				res := rec.Result()
				defer res.Body.Close()
				if got := res.Header.Get("Content-Type"); got != "application/json" {
					t.Errorf("Content-Type = %q, want application/json", got)
				}
				if !json.Valid(rec.Body.Bytes()) {
					t.Errorf("invalid JSON response: %q", rec.Body.String())
				}
			}
			if tt.want == http.StatusNotFound || tt.want == http.StatusInternalServerError {
				res := rec.Result()
				defer res.Body.Close()
				if got := res.Header.Get("Content-Type"); got != "text/plain; charset=utf-8" {
					t.Errorf("error Content-Type = %q, want text/plain; charset=utf-8", got)
				}
			}
		})
	}
	for _, url := range []string{"/contenthub/banner", "/contenthubs", "/contenthub/sdk/banner"} {
		t.Run("unauthenticated browser "+url, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, url, nil)
			req.Header.Set("Accept", "text/html")
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			res := rec.Result()
			defer res.Body.Close()
			if res.StatusCode != http.StatusFound {
				t.Errorf("status = %d, want %d", res.StatusCode, http.StatusFound)
			}
			if got := res.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
				t.Errorf("Content-Type = %q, want text/html; charset=utf-8", got)
			}
			if got := res.Header.Get("Location"); got != "/auth/login" {
				t.Errorf("Location = %q, want /auth/login", got)
			}
		})
	}
}
