package flagmetrics

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/caramelotech/flaguinho/internal/authutils"
	"github.com/caramelotech/flaguinho/internal/ctxlog"
	"github.com/caramelotech/flaguinho/internal/env"
	"github.com/caramelotech/flaguinho/internal/middlewares"
)

type fakeChecker struct {
	allowed map[string]bool
}

func (f fakeChecker) HasProjectAccess(ctx context.Context, email, project string) (bool, error) {
	return f.allowed[project], nil
}

func (f fakeChecker) MustChangePassword(ctx context.Context, email string) (bool, error) {
	return false, nil
}

type memoryStore struct {
	mu     sync.Mutex
	events map[string]Event
	err    error
}

func newMemoryStore() *memoryStore {
	return &memoryStore{events: map[string]Event{}}
}

func (s *memoryStore) Merge(ctx context.Context, project string, events []Event) (MergeResult, error) {
	if s.err != nil {
		return MergeResult{}, s.err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var result MergeResult
	for _, event := range events {
		key := project + "/" + event.EventID
		if _, exists := s.events[key]; exists {
			result.Duplicates++
			continue
		}
		s.events[key] = event
		result.Accepted++
	}
	return result, nil
}

func (s *memoryStore) Histogram(ctx context.Context, project, flagName string, from, to time.Time, step time.Duration) ([]Bucket, error) {
	return nil, nil
}

func (s *memoryStore) Ready(ctx context.Context) error {
	return s.err
}

func (s *memoryStore) get(project, eventID string) (Event, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	event, ok := s.events[project+"/"+eventID]
	return event, ok
}

type logCapture struct {
	mu   sync.Mutex
	text strings.Builder
}

func (c *logCapture) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.text.Write(p)
}

func (c *logCapture) String() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.text.String()
}

func metricsMux(store Store, logs *logCapture) http.Handler {
	env.Override(env.Environment{
		SecretKey:       "test-secret",
		ServiceClientAT: "service-token",
		SDKClientAT:     "sdk-token",
	})
	handler := NewHandler(store, fakeFlags{}, fakeChecker{allowed: map[string]bool{"checkout": true}})
	mux := http.NewServeMux()
	for pattern, route := range handler.GetRoutes() {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			if logs != nil {
				logger := slog.New(slog.NewTextHandler(logs, nil))
				r = r.WithContext(ctxlog.SetLogger(r.Context(), logger))
			}
			route(w, r)
		})
	}
	return http.MaxBytesHandler(mux, 1<<20)
}

func loginCookie(t *testing.T, email string) *http.Cookie {
	t.Helper()
	token, err := authutils.CreateToken(map[string]string{"email": email})
	if err != nil {
		t.Fatal(err)
	}
	return &http.Cookie{Name: middlewares.SessionCookieName, Value: token}
}

func validEvent(id, flag string, value bool) map[string]any {
	return map[string]any{
		"eventId":  id,
		"flagName": flag,
		"type":     "read",
		"eventAt":  time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
		"value":    value,
	}
}

func postMetrics(t *testing.T, handler http.Handler, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var raw []byte
	switch value := body.(type) {
	case string:
		raw = []byte(value)
	case []byte:
		raw = value
	default:
		var err error
		raw, err = json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(http.MethodPost, "/featureflag/checkout/metrics", bytes.NewReader(raw))
	if token != "" {
		req.Header.Set("Authorization", token)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestMetricsStatusAndIngest(t *testing.T) {
	store := newMemoryStore()
	logs := &logCapture{}
	handler := metricsMux(store, logs)

	t.Run("005-01 status with metrics on", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/featureflag/checkout/metrics/status", nil)
		req.Header.Set("Authorization", "service-token")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		var body map[string]bool
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || !body["enabled"] {
			t.Fatalf("body = %s, want enabled true", rec.Body.String())
		}
	})

	t.Run("005-03 status without credential", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/featureflag/checkout/metrics/status", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("005-04 status with SDK token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/featureflag/checkout/metrics/status", nil)
		req.Header.Set("Authorization", "sdk-token")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
	})

	t.Run("005-05 ingest stores the read", func(t *testing.T) {
		rec := postMetrics(t, handler, "sdk-token", map[string]any{
			"events": []any{validEvent("550e8400-e29b-41d4-a716-446655440000", "checkout_v2", true)},
		})
		if rec.Code != http.StatusAccepted {
			t.Fatalf("status = %d, want 202, body=%s", rec.Code, rec.Body.String())
		}
		event, ok := store.get("checkout", "550e8400-e29b-41d4-a716-446655440000")
		if !ok || event.FlagName != "checkout_v2" || !event.Value {
			t.Fatalf("stored event = %+v, want checkout_v2 true", event)
		}
	})

	t.Run("005-06 resend keeps the stored value", func(t *testing.T) {
		rec := postMetrics(t, handler, "sdk-token", map[string]any{
			"events": []any{validEvent("550e8400-e29b-41d4-a716-446655440000", "checkout_v2", false)},
		})
		if rec.Code != http.StatusAccepted {
			t.Fatalf("status = %d, want 202", rec.Code)
		}
		event, _ := store.get("checkout", "550e8400-e29b-41d4-a716-446655440000")
		if !event.Value {
			t.Fatal("stored value changed, want true")
		}
	})

	t.Run("005-07 batch stores each flagName", func(t *testing.T) {
		rec := postMetrics(t, handler, "sdk-token", map[string]any{
			"events": []any{
				validEvent("event-checkout-v2", "checkout_v2", true),
				validEvent("event-checkout-banner", "checkout_banner", false),
			},
		})
		if rec.Code != http.StatusAccepted {
			t.Fatalf("status = %d, want 202", rec.Code)
		}
		first, okFirst := store.get("checkout", "event-checkout-v2")
		second, okSecond := store.get("checkout", "event-checkout-banner")
		if !okFirst || !okSecond || first.FlagName != "checkout_v2" || second.FlagName != "checkout_banner" {
			t.Fatalf("stored flags = (%+v, %+v)", first, second)
		}
	})

	t.Run("005-08 missing eventId is discarded", func(t *testing.T) {
		rec := postMetrics(t, handler, "sdk-token", map[string]any{
			"events": []any{
				validEvent("", "checkout_v2", true),
				validEvent("event-valid", "checkout_v2", true),
			},
		})
		if rec.Code != http.StatusAccepted {
			t.Fatalf("status = %d, want 202", rec.Code)
		}
		if _, ok := store.get("checkout", "event-valid"); !ok {
			t.Fatal("valid event was not stored")
		}
		if !strings.Contains(logs.String(), "discarded metric event") {
			t.Fatalf("log = %s, want WARN discard", logs.String())
		}
	})

	t.Run("005-09 eventAt outside 24h is discarded", func(t *testing.T) {
		event := validEvent("event-old", "checkout_v2", true)
		event["eventAt"] = time.Now().UTC().Add(-48 * time.Hour).Format(time.RFC3339)
		rec := postMetrics(t, handler, "sdk-token", map[string]any{"events": []any{event}})
		if rec.Code != http.StatusAccepted {
			t.Fatalf("status = %d, want 202", rec.Code)
		}
		if _, ok := store.get("checkout", "event-old"); ok {
			t.Fatal("old event was stored")
		}
	})

	t.Run("005-11 ingest without credential", func(t *testing.T) {
		rec := postMetrics(t, handler, "", map[string]any{
			"events": []any{validEvent("event-auth", "checkout_v2", true)},
		})
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("005-12 member without project access", func(t *testing.T) {
		raw, _ := json.Marshal(map[string]any{
			"events": []any{validEvent("event-member", "checkout_v2", true)},
		})
		req := httptest.NewRequest(http.MethodPost, "/featureflag/checkout/metrics", bytes.NewReader(raw))
		req.AddCookie(loginCookie(t, "member@example.com"))
		handler := metricsMux(newMemoryStore(), nil)
		handler = withDeniedMember(handler)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden || strings.TrimSpace(rec.Body.String()) != "no access to this project" {
			t.Fatalf("response = (%d, %q), want 403 no access to this project", rec.Code, rec.Body.String())
		}
	})

	t.Run("005-13 body above 1 MiB", func(t *testing.T) {
		rec := postMetrics(t, handler, "sdk-token", bytes.Repeat([]byte("a"), (1<<20)+1))
		if rec.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("status = %d, want 413", rec.Code)
		}
	})

	t.Run("005-15 invalid JSON", func(t *testing.T) {
		rec := postMetrics(t, handler, "sdk-token", "{")
		if rec.Code != http.StatusBadRequest || strings.TrimSpace(rec.Body.String()) != "invalid JSON body" {
			t.Fatalf("response = (%d, %q), want 400 invalid JSON body", rec.Code, rec.Body.String())
		}
	})

	t.Run("005-16 invalid project", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/featureflag/Checkout/metrics/status", nil)
		req.Header.Set("Authorization", "service-token")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", rec.Code)
		}
	})
}

func withDeniedMember(next http.Handler) http.Handler {
	env.Override(env.Environment{
		SecretKey:       "test-secret",
		ServiceClientAT: "service-token",
		SDKClientAT:     "sdk-token",
	})
	handler := NewHandler(newMemoryStore(), fakeFlags{}, fakeChecker{allowed: map[string]bool{}})
	mux := http.NewServeMux()
	for pattern, route := range handler.GetRoutes() {
		mux.HandleFunc(pattern, route)
	}
	return mux
}

func TestMetricsDisabledAndStoreFailure(t *testing.T) {
	t.Run("005-02 status disabled", func(t *testing.T) {
		handler := metricsMux(nil, nil)
		req := httptest.NewRequest(http.MethodGet, "/featureflag/checkout/metrics/status", nil)
		req.Header.Set("Authorization", "sdk-token")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound || strings.TrimSpace(rec.Body.String()) != "metrics_disabled" {
			t.Fatalf("response = (%d, %q), want 404 metrics_disabled", rec.Code, rec.Body.String())
		}
	})

	t.Run("005-10 ingest disabled", func(t *testing.T) {
		handler := metricsMux(nil, nil)
		rec := postMetrics(t, handler, "sdk-token", map[string]any{
			"events": []any{validEvent("event-off", "checkout_v2", true)},
		})
		if rec.Code != http.StatusNotFound || strings.TrimSpace(rec.Body.String()) != "metrics_disabled" {
			t.Fatalf("response = (%d, %q), want 404 metrics_disabled", rec.Code, rec.Body.String())
		}
	})

	t.Run("005-14 store write failure", func(t *testing.T) {
		store := newMemoryStore()
		store.err = errors.New("mongo down")
		handler := metricsMux(store, nil)
		rec := postMetrics(t, handler, "sdk-token", map[string]any{
			"events": []any{validEvent("event-fail", "checkout_v2", true)},
		})
		if rec.Code != http.StatusServiceUnavailable || strings.TrimSpace(rec.Body.String()) != "metrics store unavailable" {
			t.Fatalf("response = (%d, %q), want 503 metrics store unavailable", rec.Code, rec.Body.String())
		}
	})
}
