package flagmetrics

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/caramelotech/flaguinho/internal/authutils"
	"github.com/caramelotech/flaguinho/internal/env"
	"github.com/caramelotech/flaguinho/internal/errorutils"
	"github.com/caramelotech/flaguinho/internal/featureflag"
	"github.com/caramelotech/flaguinho/internal/middlewares"
	"github.com/google/uuid"
)

type fakeFlags struct {
	missing bool
}

func (f fakeFlags) SaveFF(context.Context, string, featureflag.Entity) error   { return nil }
func (f fakeFlags) CreateFF(context.Context, string, featureflag.Entity) error { return nil }
func (f fakeFlags) SaveFFIfVersion(context.Context, string, featureflag.Entity, featureflag.Version) error {
	return nil
}
func (f fakeFlags) DeleteFFIfVersion(context.Context, string, string, uuid.UUID, featureflag.Version) error {
	return nil
}
func (f fakeFlags) GetAllFF(context.Context, string) (map[string]featureflag.Entity, error) {
	return nil, nil
}
func (f fakeFlags) DeleteFF(context.Context, string, string) error { return nil }
func (f fakeFlags) ListProjects(context.Context) ([]string, error) { return nil, nil }
func (f fakeFlags) GetFF(ctx context.Context, project, key string) (featureflag.Entity, error) {
	if f.missing || key != "checkout_v2" {
		return featureflag.Entity{}, errorutils.NewNotFoundError("featureflag")
	}
	return featureflag.Entity{FlagName: key, Active: true}, nil
}

type fakeHistogramStore struct {
	buckets []Bucket
}

func (s fakeHistogramStore) Merge(ctx context.Context, project string, events []Event) (MergeResult, error) {
	return MergeResult{}, nil
}

func (s fakeHistogramStore) Histogram(ctx context.Context, project, flagName string, from, to time.Time, step time.Duration) ([]Bucket, error) {
	return s.buckets, nil
}

func (s fakeHistogramStore) Ready(ctx context.Context) error {
	return nil
}

func histogramMux(store Store, flags featureflag.Adapter, allowed map[string]bool) http.Handler {
	env.Override(env.Environment{
		SecretKey:         "test-secret",
		ProjectSDKSecrets: map[string]string{"checkout": "sdk-token"},
	})
	handler := NewHandler(store, flags, fakeChecker{allowed: allowed})
	mux := http.NewServeMux()
	for pattern, route := range handler.GetRoutes() {
		mux.HandleFunc(pattern, route)
	}
	return mux
}

func readerCookie() *http.Cookie {
	value, err := authutils.CreateToken(map[string]string{"email": "reader@example.com"})
	if err != nil {
		panic(err)
	}
	return &http.Cookie{Name: middlewares.SessionCookieName, Value: value}
}

func getHistogram(handler http.Handler, path, token string, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if token == "service-token" {
		cookie = readerCookie()
		token = ""
	}
	if token != "" {
		req.Header.Set("Authorization", token)
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestHistogram(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Hour)
	store := fakeHistogramStore{buckets: []Bucket{{
		At: now.Add(-time.Hour), True: 1, False: 0, Total: 1,
	}}}
	handler := histogramMux(store, fakeFlags{}, map[string]bool{"checkout": true})

	t.Run("006-01 default window uses step 1h", func(t *testing.T) {
		rec := getHistogram(handler, "/featureflag/checkout/metrics/checkout_v2", "service-token", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200, body=%s", rec.Code, rec.Body.String())
		}
		var body struct {
			Step    string `json:"step"`
			Buckets []struct {
				True  int `json:"true"`
				False int `json:"false"`
				Total int `json:"total"`
			} `json:"buckets"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body.Step != "1h" || len(body.Buckets) == 0 {
			t.Fatalf("body = %s, want step 1h and buckets", rec.Body.String())
		}
		for _, bucket := range body.Buckets {
			if bucket.Total != bucket.True+bucket.False {
				t.Fatalf("bucket = %+v, want true, false and total", bucket)
			}
		}
	})

	t.Run("006-02 empty buckets are zero", func(t *testing.T) {
		empty := histogramMux(fakeHistogramStore{}, fakeFlags{}, map[string]bool{"checkout": true})
		from := time.Now().UTC().Add(-2 * time.Hour).Format(time.RFC3339)
		to := time.Now().UTC().Format(time.RFC3339)
		rec := getHistogram(empty, "/featureflag/checkout/metrics/checkout_v2?from="+from+"&to="+to, "service-token", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200, body=%s", rec.Code, rec.Body.String())
		}
		var body struct {
			Buckets []struct {
				True  int `json:"true"`
				False int `json:"false"`
				Total int `json:"total"`
			} `json:"buckets"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if len(body.Buckets) == 0 {
			t.Fatal("expected buckets")
		}
		for _, bucket := range body.Buckets {
			if bucket.True != 0 || bucket.False != 0 || bucket.Total != 0 {
				t.Fatalf("bucket = %+v, want zeros", bucket)
			}
		}
	})

	t.Run("006-03 step 5m", func(t *testing.T) {
		rec := getHistogram(handler, "/featureflag/checkout/metrics/checkout_v2?step=5m", "service-token", nil)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"step":"5m"`) {
			t.Fatalf("response = (%d, %s), want step 5m", rec.Code, rec.Body.String())
		}
	})

	t.Run("006-04 window above 48h", func(t *testing.T) {
		from := time.Now().UTC().Add(-49 * time.Hour).Format(time.RFC3339)
		to := time.Now().UTC().Format(time.RFC3339)
		rec := getHistogram(handler, "/featureflag/checkout/metrics/checkout_v2?from="+from+"&to="+to, "service-token", nil)
		if rec.Code != http.StatusBadRequest || strings.TrimSpace(rec.Body.String()) != "invalid histogram query" {
			t.Fatalf("response = (%d, %q), want 400 invalid histogram query", rec.Code, rec.Body.String())
		}
	})

	t.Run("006-05 invalid step", func(t *testing.T) {
		rec := getHistogram(handler, "/featureflag/checkout/metrics/checkout_v2?step=1m", "service-token", nil)
		if rec.Code != http.StatusBadRequest || strings.TrimSpace(rec.Body.String()) != "invalid histogram query" {
			t.Fatalf("response = (%d, %q), want 400 invalid histogram query", rec.Code, rec.Body.String())
		}
	})

	t.Run("006-06 deleted flag", func(t *testing.T) {
		missing := histogramMux(store, fakeFlags{missing: true}, map[string]bool{"checkout": true})
		rec := getHistogram(missing, "/featureflag/checkout/metrics/checkout_v2", "service-token", nil)
		if rec.Code != http.StatusNotFound || strings.TrimSpace(rec.Body.String()) != "not found featureflag" {
			t.Fatalf("response = (%d, %q), want 404 not found featureflag", rec.Code, rec.Body.String())
		}
	})

	t.Run("006-07 SDK token", func(t *testing.T) {
		rec := getHistogram(handler, "/featureflag/checkout/metrics/checkout_v2", "sdk-token", nil)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("006-08 member without access", func(t *testing.T) {
		token, err := authutils.CreateToken(map[string]string{"email": "member@example.com"})
		if err != nil {
			t.Fatal(err)
		}
		denied := histogramMux(store, fakeFlags{}, map[string]bool{})
		rec := getHistogram(denied, "/featureflag/checkout/metrics/checkout_v2", "", &http.Cookie{
			Name: middlewares.SessionCookieName, Value: token,
		})
		if rec.Code != http.StatusForbidden || strings.TrimSpace(rec.Body.String()) != "no access to this project" {
			t.Fatalf("response = (%d, %q), want 403 no access to this project", rec.Code, rec.Body.String())
		}
	})

	t.Run("006-10 without credential", func(t *testing.T) {
		rec := getHistogram(handler, "/featureflag/checkout/metrics/checkout_v2", "", nil)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("006-11 two event ids count twice", func(t *testing.T) {
		counted := histogramMux(fakeHistogramStore{buckets: []Bucket{{
			At: now, True: 2, Total: 2,
		}}}, fakeFlags{}, map[string]bool{"checkout": true})
		from := now.Add(-time.Hour).Format(time.RFC3339)
		to := now.Add(time.Hour).Format(time.RFC3339)
		rec := getHistogram(counted, "/featureflag/checkout/metrics/checkout_v2?from="+from+"&to="+to+"&step=1h", "service-token", nil)
		assertBucket(t, rec, now, 2, 2)
	})

	t.Run("006-12 resent event id counts once", func(t *testing.T) {
		counted := histogramMux(fakeHistogramStore{buckets: []Bucket{{
			At: now, True: 1, Total: 1,
		}}}, fakeFlags{}, map[string]bool{"checkout": true})
		from := now.Add(-time.Hour).Format(time.RFC3339)
		to := now.Add(time.Hour).Format(time.RFC3339)
		rec := getHistogram(counted, "/featureflag/checkout/metrics/checkout_v2?from="+from+"&to="+to+"&step=1h", "service-token", nil)
		assertBucket(t, rec, now, 1, 1)
	})
}

func TestHistogramDisabled(t *testing.T) {
	handler := histogramMux(nil, fakeFlags{}, map[string]bool{"checkout": true})
	rec := getHistogram(handler, "/featureflag/checkout/metrics/checkout_v2", "service-token", nil)
	if rec.Code != http.StatusNotFound || strings.TrimSpace(rec.Body.String()) != "metrics_disabled" {
		t.Fatalf("006-09 response = (%d, %q), want 404 metrics_disabled", rec.Code, rec.Body.String())
	}
}

func assertBucket(t *testing.T, rec *httptest.ResponseRecorder, at time.Time, wantTrue, wantTotal int) {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Buckets []struct {
			At    string `json:"at"`
			True  int    `json:"true"`
			Total int    `json:"total"`
		} `json:"buckets"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	wantAt := at.UTC().Format(time.RFC3339)
	for _, bucket := range body.Buckets {
		if bucket.At == wantAt {
			if bucket.True != wantTrue || bucket.Total != wantTotal {
				t.Fatalf("bucket = %+v, want true %d total %d", bucket, wantTrue, wantTotal)
			}
			return
		}
	}
	t.Fatalf("bucket %s not found in %s", wantAt, rec.Body.String())
}
