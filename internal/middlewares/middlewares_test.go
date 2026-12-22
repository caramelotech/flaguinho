package middlewares

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/caramelotech/flaguinho/internal/authutils"
	"github.com/caramelotech/flaguinho/internal/ctxutils"
	"github.com/caramelotech/flaguinho/internal/env"
)

func TestLogger_CountsRequestsByRoute(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items/{key}", Logger(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	for _, path := range []string{"/items/a", "/items/b"} {
		mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
	}

	if got := requestsTotal.Get("GET /items/{key} 404"); got == nil || got.String() != "2" {
		t.Errorf("http_requests_total = %v, want 2", got)
	}
}

func TestRequireLogin(t *testing.T) {
	env.Override(env.Environment{SecretKey: "test-secret", ServiceClientAT: "service-token"})

	handlerCalled := false
	var gotEmail any
	next := func(w http.ResponseWriter, r *http.Request) {
		handlerCalled = true
		gotEmail = ctxutils.GetValueCtx(r.Context(), ctxutils.EMAIL_KEY)
		w.WriteHeader(http.StatusOK)
	}

	t.Run("missing cookie returns 401 for API calls", func(t *testing.T) {
		handlerCalled = false
		req := httptest.NewRequest(http.MethodPatch, "/featureflag/checkout", nil)
		rec := httptest.NewRecorder()

		RequireLogin(next)(rec, req)

		if handlerCalled {
			t.Error("handler should not be called without a session cookie")
		}
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("missing cookie redirects to /auth/login for page navigation", func(t *testing.T) {
		handlerCalled = false
		req := httptest.NewRequest(http.MethodGet, "/dashboard/", nil)
		req.Header.Set("Accept", "text/html")
		rec := httptest.NewRecorder()

		RequireLogin(next)(rec, req)

		if handlerCalled {
			t.Error("handler should not be called without a session cookie")
		}
		if rec.Code != http.StatusFound {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusFound)
		}
		if loc := rec.Header().Get("Location"); loc != "/auth/login" {
			t.Errorf("Location = %q, want /auth/login", loc)
		}
	})

	t.Run("valid session cookie propagates the email in context", func(t *testing.T) {
		handlerCalled = false
		token, err := authutils.CreateToken(map[string]string{"email": "alice@example.com"})
		if err != nil {
			t.Fatalf("CreateToken() unexpected error = %v", err)
		}

		req := httptest.NewRequest(http.MethodPatch, "/featureflag/checkout", nil)
		req.AddCookie(&http.Cookie{Name: SessionCookieName, Value: token})
		rec := httptest.NewRecorder()

		RequireLogin(next)(rec, req)

		if !handlerCalled {
			t.Fatal("handler should be called with a valid session cookie")
		}
		if gotEmail != "alice@example.com" {
			t.Errorf("email in context = %v, want alice@example.com", gotEmail)
		}
	})
}

func TestRequireServiceOrLogin(t *testing.T) {
	env.Override(env.Environment{SecretKey: "test-secret", ServiceClientAT: "service-token"})

	var gotEmail any
	next := func(w http.ResponseWriter, r *http.Request) {
		gotEmail = ctxutils.GetValueCtx(r.Context(), ctxutils.EMAIL_KEY)
		w.WriteHeader(http.StatusOK)
	}

	t.Run("static service token bypasses the cookie check", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPatch, "/featureflag/checkout", nil)
		req.Header.Set("Authorization", "service-token")
		rec := httptest.NewRecorder()

		RequireServiceOrLogin(next)(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if gotEmail != "service-account" {
			t.Errorf("email in context = %v, want service-account", gotEmail)
		}
	})

	t.Run("missing service token falls back to RequireLogin", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPatch, "/featureflag/checkout", nil)
		rec := httptest.NewRecorder()

		RequireServiceOrLogin(next)(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})
}

func TestRequireReaderOrLogin(t *testing.T) {
	next := func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }

	tests := []struct {
		name  string
		guard func(http.HandlerFunc) http.HandlerFunc
		token string
		sdkAT string
		want  int
	}{
		{"sdk token reads", RequireReaderOrLogin, "sdk-token", "sdk-token", http.StatusOK},
		{"service token reads", RequireReaderOrLogin, "service-token", "sdk-token", http.StatusOK},
		{"unknown token is rejected", RequireReaderOrLogin, "other", "sdk-token", http.StatusUnauthorized},
		{"missing token is rejected even if none is configured", RequireReaderOrLogin, "", "", http.StatusUnauthorized},
		{"sdk token is rejected on admin routes", RequireServiceOrLogin, "sdk-token", "sdk-token", http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env.Override(env.Environment{SecretKey: "test-secret", ServiceClientAT: "service-token", SDKClientAT: tt.sdkAT})
			req := httptest.NewRequest(http.MethodGet, "/contenthubs", nil)
			req.Header.Set("Authorization", tt.token)
			rec := httptest.NewRecorder()

			tt.guard(next)(rec, req)

			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}
