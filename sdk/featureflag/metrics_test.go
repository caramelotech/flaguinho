package featureflag

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type metricsServer struct {
	statusCode atomic.Int32
	statusBody atomic.Value
	postCode   atomic.Int32
	postBody   atomic.Value
	posts      atomic.Int32
	blockPost  atomic.Bool
	mu         sync.Mutex
	batches    []metricsBatch
	statusHits atomic.Int32
}

func newMetricsServer() *metricsServer {
	server := &metricsServer{}
	server.statusCode.Store(http.StatusOK)
	server.statusBody.Store(`{"enabled":true}`)
	server.postCode.Store(http.StatusAccepted)
	server.postBody.Store("")
	return server
}

func (s *metricsServer) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/all"):
			io.WriteString(w, `[{"flag_name":"checkout_v2","active":true}]`)
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/metrics/status"):
			s.statusHits.Add(1)
			w.WriteHeader(int(s.statusCode.Load()))
			io.WriteString(w, s.statusBody.Load().(string))
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/metrics"):
			if s.blockPost.Load() {
				<-r.Context().Done()
				return
			}
			var batch metricsBatch
			_ = json.NewDecoder(r.Body).Decode(&batch)
			s.mu.Lock()
			s.batches = append(s.batches, batch)
			s.mu.Unlock()
			s.posts.Add(1)
			w.WriteHeader(int(s.postCode.Load()))
			io.WriteString(w, s.postBody.Load().(string))
		default:
			http.NotFound(w, r)
		}
	})
}

func (s *metricsServer) snapshot() []metricsBatch {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]metricsBatch(nil), s.batches...)
}

func startMetricsSDK(t *testing.T, server *httptest.Server) (*FeatureFlagSDK, context.CancelFunc) {
	t.Helper()
	sdk := NewFeatureFlagSDK(server.URL, "checkout").WithToken("sdk")
	sdk.metricsInterval = time.Hour
	ctx, cancel := context.WithCancel(context.Background())
	go sdk.Listen(ctx)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if sdk.GetFeatureFlag("checkout_v2").Val() {
			return sdk, cancel
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	t.Fatal("flag was not loaded")
	return nil, nil
}

func waitMetricsOn(t *testing.T, sdk *FeatureFlagSDK) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		sdk.metricsMu.Lock()
		on := sdk.metricsState == metricsStatusOn
		sdk.metricsMu.Unlock()
		if on {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("metrics were not confirmed")
}

func bufferLen(sdk *FeatureFlagSDK) int {
	sdk.metricsMu.Lock()
	defer sdk.metricsMu.Unlock()
	return len(sdk.metricsBuf)
}

func TestMetricsCollection(t *testing.T) {
	state := newMetricsServer()
	server := httptest.NewServer(state.handler())
	defer server.Close()

	t.Run("007-01 successful read records a metric", func(t *testing.T) {
		sdk, cancel := startMetricsSDK(t, server)
		defer cancel()
		waitMetricsOn(t, sdk)
		if !sdk.GetFeatureFlag("checkout_v2").Val() {
			t.Fatal("GetFeatureFlag() = false, want true")
		}
		sdk.metricsMu.Lock()
		defer sdk.metricsMu.Unlock()
		if len(sdk.metricsBuf) == 0 || sdk.metricsBuf[len(sdk.metricsBuf)-1].FlagName != "checkout_v2" || sdk.metricsBuf[len(sdk.metricsBuf)-1].Type != "read" {
			t.Fatalf("buffer = %+v, want checkout_v2 read", sdk.metricsBuf)
		}
	})

	t.Run("007-02 missing flag does not record", func(t *testing.T) {
		sdk, cancel := startMetricsSDK(t, server)
		defer cancel()
		waitMetricsOn(t, sdk)
		before := bufferLen(sdk)
		got := sdk.GetFeatureFlag("flag_inexistente")
		if got.Error != ErrNotFoundFeatureFlag {
			t.Fatalf("error = %v, want missing flag", got.Error)
		}
		if bufferLen(sdk) != before {
			t.Fatal("missing flag recorded a metric")
		}
	})

	t.Run("007-03 read before confirmation is not buffered", func(t *testing.T) {
		sdk := NewFeatureFlagSDK(server.URL, "checkout").WithToken("sdk")
		sdk.storeFlags(map[string]Flag{"checkout_v2": {FlagName: "checkout_v2", Active: true}})
		if !sdk.GetFeatureFlag("checkout_v2").Val() {
			t.Fatal("GetFeatureFlag() = false, want true")
		}
		if bufferLen(sdk) != 0 {
			t.Fatal("read before confirmation entered the buffer")
		}
	})
}

func TestMetricsStatusOutcomes(t *testing.T) {
	t.Run("007-04 metrics_disabled does not collect", func(t *testing.T) {
		state := newMetricsServer()
		state.statusCode.Store(http.StatusNotFound)
		state.statusBody.Store("metrics_disabled")
		server := httptest.NewServer(state.handler())
		defer server.Close()
		sdk, cancel := startMetricsSDK(t, server)
		defer cancel()
		time.Sleep(50 * time.Millisecond)
		sdk.GetFeatureFlag("checkout_v2")
		if bufferLen(sdk) != 0 || state.posts.Load() != 0 {
			t.Fatal("metrics_disabled still collected or sent")
		}
	})

	t.Run("007-05 status 401 does not collect", func(t *testing.T) {
		var logs bytes.Buffer
		slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
		state := newMetricsServer()
		state.statusCode.Store(http.StatusUnauthorized)
		state.statusBody.Store("")
		server := httptest.NewServer(state.handler())
		defer server.Close()
		sdk, cancel := startMetricsSDK(t, server)
		defer cancel()
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) && !strings.Contains(logs.String(), "metrics status refused") {
			time.Sleep(10 * time.Millisecond)
		}
		sdk.GetFeatureFlag("checkout_v2")
		if bufferLen(sdk) != 0 {
			t.Fatal("401 status still collected")
		}
		if !strings.Contains(logs.String(), "metrics status refused") {
			t.Fatalf("log = %s, want refusal log", logs.String())
		}
	})

	t.Run("007-16 temporary status failure retries", func(t *testing.T) {
		state := newMetricsServer()
		state.statusCode.Store(http.StatusServiceUnavailable)
		server := httptest.NewServer(state.handler())
		defer server.Close()
		sdk, cancel := startMetricsSDK(t, server)
		defer cancel()
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) && state.statusHits.Load() < 1 {
			time.Sleep(10 * time.Millisecond)
		}
		state.statusCode.Store(http.StatusOK)
		waitMetricsOn(t, sdk)
		if state.statusHits.Load() < 2 {
			t.Fatalf("status hits = %d, want a retry", state.statusHits.Load())
		}
		sdk.GetFeatureFlag("checkout_v2")
		if bufferLen(sdk) == 0 {
			t.Fatal("read after confirmation was not recorded")
		}
	})
}

func TestMetricsBufferAndSend(t *testing.T) {
	t.Run("007-06 full buffer drops the new metric", func(t *testing.T) {
		t.Setenv("FLAGUINHO_METRICS_BUFFER_LIMIT", "1")
		state := newMetricsServer()
		server := httptest.NewServer(state.handler())
		defer server.Close()
		sdk, cancel := startMetricsSDK(t, server)
		defer cancel()
		waitMetricsOn(t, sdk)
		sdk.GetFeatureFlag("checkout_v2")
		if !sdk.GetFeatureFlag("checkout_v2").Val() {
			t.Fatal("GetFeatureFlag() = false, want true")
		}
		if bufferLen(sdk) != 1 {
			t.Fatalf("buffer = %d, want 1", bufferLen(sdk))
		}
	})

	t.Run("007-07 task sends at most 2000 events", func(t *testing.T) {
		state := newMetricsServer()
		server := httptest.NewServer(state.handler())
		defer server.Close()
		sdk := NewFeatureFlagSDK(server.URL, "checkout").WithToken("sdk")
		sdk.metricsState = metricsStatusOn
		sdk.metricsBuf = make([]metricEvent, 2001)
		for i := range sdk.metricsBuf {
			sdk.metricsBuf[i] = newMetricEvent("checkout_v2", true)
		}
		if err := sdk.flushMetrics(context.Background(), false); err != nil {
			t.Fatal(err)
		}
		batches := state.snapshot()
		if len(batches) == 0 || len(batches[0].Events) != 2000 {
			t.Fatalf("first batch = %d events, want 2000", len(batches[0].Events))
		}
		raw, _ := json.Marshal(batches[0])
		if len(raw) >= 1<<20 {
			t.Fatalf("batch JSON = %d bytes, want below 1 MiB", len(raw))
		}
	})

	t.Run("007-08 temporary failure resends the same event", func(t *testing.T) {
		state := newMetricsServer()
		state.postCode.Store(http.StatusServiceUnavailable)
		server := httptest.NewServer(state.handler())
		defer server.Close()
		sdk := NewFeatureFlagSDK(server.URL, "checkout").WithToken("sdk")
		sdk.metricsState = metricsStatusOn
		event := metricEvent{EventID: "event-1", FlagName: "checkout_v2", Type: "read", EventAt: "2026-12-22T00:00:00.000Z", Value: true}
		sdk.metricsBuf = []metricEvent{event}
		_ = sdk.flushMetrics(context.Background(), false)
		state.postCode.Store(http.StatusAccepted)
		_ = sdk.flushMetrics(context.Background(), false)
		batches := state.snapshot()
		if len(batches) < 2 || batches[1].Events[0].EventID != "event-1" || batches[1].Events[0].EventAt != event.EventAt {
			t.Fatalf("batches = %+v, want the same eventId and eventAt", batches)
		}
	})

	t.Run("007-09 413 discards the batch", func(t *testing.T) {
		state := newMetricsServer()
		state.postCode.Store(http.StatusRequestEntityTooLarge)
		server := httptest.NewServer(state.handler())
		defer server.Close()
		sdk := NewFeatureFlagSDK(server.URL, "checkout").WithToken("sdk")
		sdk.metricsState = metricsStatusOn
		sdk.metricsBuf = []metricEvent{newMetricEvent("checkout_v2", true)}
		_ = sdk.flushMetrics(context.Background(), false)
		if bufferLen(sdk) != 0 || sdk.metricsLosses == 0 {
			t.Fatalf("buffer = %d losses = %d, want discarded batch", bufferLen(sdk), sdk.metricsLosses)
		}
	})

	t.Run("007-10 metrics_disabled on POST stops collection", func(t *testing.T) {
		state := newMetricsServer()
		state.postCode.Store(http.StatusNotFound)
		state.postBody.Store("metrics_disabled")
		server := httptest.NewServer(state.handler())
		defer server.Close()
		sdk := NewFeatureFlagSDK(server.URL, "checkout").WithToken("sdk")
		sdk.metricsState = metricsStatusOn
		sdk.storeFlags(map[string]Flag{"checkout_v2": {FlagName: "checkout_v2", Active: true}})
		sdk.metricsBuf = []metricEvent{newMetricEvent("checkout_v2", true)}
		_ = sdk.flushMetrics(context.Background(), false)
		sdk.GetFeatureFlag("checkout_v2")
		if bufferLen(sdk) != 0 {
			t.Fatal("collection continued after metrics_disabled")
		}
	})

	t.Run("007-11 401 on POST stops collection", func(t *testing.T) {
		state := newMetricsServer()
		state.postCode.Store(http.StatusUnauthorized)
		server := httptest.NewServer(state.handler())
		defer server.Close()
		sdk := NewFeatureFlagSDK(server.URL, "checkout").WithToken("sdk")
		sdk.metricsState = metricsStatusOn
		sdk.storeFlags(map[string]Flag{"checkout_v2": {FlagName: "checkout_v2", Active: true}})
		sdk.metricsBuf = []metricEvent{newMetricEvent("checkout_v2", true)}
		_ = sdk.flushMetrics(context.Background(), false)
		sdk.GetFeatureFlag("checkout_v2")
		if bufferLen(sdk) != 0 {
			t.Fatal("collection continued after 401")
		}
	})
}

func TestMetricsCloseAndLogs(t *testing.T) {
	t.Run("007-12 Close sends the remaining buffer", func(t *testing.T) {
		state := newMetricsServer()
		server := httptest.NewServer(state.handler())
		defer server.Close()
		sdk := NewFeatureFlagSDK(server.URL, "checkout").WithToken("sdk")
		sdk.metricsState = metricsStatusOn
		sdk.metricsBuf = []metricEvent{newMetricEvent("checkout_v2", true)}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := sdk.Close(ctx); err != nil {
			t.Fatal(err)
		}
		if state.posts.Load() == 0 {
			t.Fatal("Close did not send the buffer")
		}
	})

	t.Run("007-13 Close with expired deadline returns error", func(t *testing.T) {
		var logs bytes.Buffer
		slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
		state := newMetricsServer()
		state.blockPost.Store(true)
		server := httptest.NewServer(state.handler())
		defer server.Close()
		sdk := NewFeatureFlagSDK(server.URL, "checkout").WithToken("sdk")
		sdk.metricsState = metricsStatusOn
		sdk.metricsBuf = []metricEvent{newMetricEvent("checkout_v2", true)}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if err := sdk.Close(ctx); err == nil {
			t.Fatal("Close() = nil, want deadline error")
		}
		if !strings.Contains(logs.String(), "metrics lost") {
			t.Fatalf("log = %s, want aggregated loss log", logs.String())
		}
	})

	t.Run("007-14 GetFeatureFlag does not log a lost metric", func(t *testing.T) {
		var logs bytes.Buffer
		slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
		sdk := NewFeatureFlagSDK("http://localhost", "checkout")
		sdk.metricsState = metricsStatusOn
		sdk.metricsLimit = 1
		sdk.metricsBuf = []metricEvent{newMetricEvent("checkout_v2", true)}
		sdk.storeFlags(map[string]Flag{"checkout_v2": {FlagName: "checkout_v2", Active: true}})
		sdk.GetFeatureFlag("checkout_v2")
		if logs.Len() != 0 {
			t.Fatalf("log = %s, want no log", logs.String())
		}
	})

	t.Run("007-15 interval losses write one ERROR with at most 5 samples", func(t *testing.T) {
		var logs bytes.Buffer
		slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
		sdk := NewFeatureFlagSDK("http://localhost", "checkout")
		for i := 0; i < 6; i++ {
			sdk.metricsMu.Lock()
			sdk.noteLossLocked(newMetricEvent("checkout_v2", true))
			sdk.metricsMu.Unlock()
		}
		sdk.logLossesIfAny()
		text := logs.String()
		if strings.Count(text, "metrics lost") != 1 || !strings.Contains(text, "count=6") {
			t.Fatalf("log = %s, want one ERROR with count 6", text)
		}
		if strings.Count(text, "checkout_v2") > 5 {
			t.Fatalf("log = %s, want at most 5 samples", text)
		}
	})
}
