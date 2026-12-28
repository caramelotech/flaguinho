package featureflag

import (
	"bytes"
	"context"
	cryptorand "crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultMetricsInterval    = 60 * time.Second
	defaultMetricsBufferLimit = 10000
	maxMetricsBatchEvents     = 2000
	maxMetricsBodyBytes       = 1 << 20
	maxMetricsLossSamples     = 5

	metricsStatusUnknown metricsState = iota
	metricsStatusOn
	metricsStatusOff

	metricsInitialBackoff = time.Second
	metricsMaxBackoff     = 30 * time.Second
)

type metricsState int

type metricEvent struct {
	EventID  string `json:"eventId"`
	FlagName string `json:"flagName"`
	Type     string `json:"type"`
	EventAt  string `json:"eventAt"`
	Value    bool   `json:"value"`
}

type metricsBatch struct {
	Events []metricEvent `json:"events"`
}

type metricsStatusReply struct {
	Enabled bool `json:"enabled"`
}

type metricsSendResult int

const (
	metricsSendAccepted metricsSendResult = iota
	metricsSendTemporary
	metricsSendTooLarge
	metricsSendDisabled
	metricsSendUnauthorized
	metricsSendPermanent
)

func metricsIntervalFromEnv() time.Duration {
	raw := os.Getenv("FLAGUINHO_METRICS_INTERVAL")
	if raw == "" {
		return defaultMetricsInterval
	}
	interval, err := time.ParseDuration(raw)
	if err != nil || interval <= 0 {
		return defaultMetricsInterval
	}
	return interval
}

func metricsBufferLimitFromEnv() int {
	raw := os.Getenv("FLAGUINHO_METRICS_BUFFER_LIMIT")
	if raw == "" {
		return defaultMetricsBufferLimit
	}
	limit, err := strconv.Atoi(raw)
	if err != nil || limit <= 0 {
		return defaultMetricsBufferLimit
	}
	return limit
}

func newEventID() string {
	var b [16]byte
	if _, err := cryptorand.Read(b[:]); err != nil {
		return ""
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func newMetricEvent(flagName string, value bool) metricEvent {
	return metricEvent{
		EventID:  newEventID(),
		FlagName: flagName,
		Type:     "read",
		EventAt:  time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
		Value:    value,
	}
}

func (ff *FeatureFlagSDK) recordRead(flagName string, value bool) {
	ff.metricsMu.Lock()
	defer ff.metricsMu.Unlock()

	if ff.metricsClosed || ff.metricsState != metricsStatusOn {
		return
	}

	event := newMetricEvent(flagName, value)
	if event.EventID == "" {
		return
	}
	if ff.metricsLimit <= 0 || len(ff.metricsBuf) >= ff.metricsLimit {
		ff.noteLossLocked(event)
		return
	}
	ff.metricsBuf = append(ff.metricsBuf, event)
}

func (ff *FeatureFlagSDK) noteLossLocked(event metricEvent) {
	ff.metricsLosses++
	if len(ff.metricsSamples) < maxMetricsLossSamples {
		ff.metricsSamples = append(ff.metricsSamples, event)
	}
}

func (ff *FeatureFlagSDK) noteLossesLocked(events []metricEvent) {
	for _, event := range events {
		ff.noteLossLocked(event)
	}
}

func (ff *FeatureFlagSDK) confirmMetrics(ctx context.Context) {
	for backoff := metricsInitialBackoff; ; backoff = min(backoff*2, metricsMaxBackoff) {
		ff.metricsMu.Lock()
		closed := ff.metricsClosed
		ff.metricsMu.Unlock()
		if closed || ctx.Err() != nil {
			return
		}

		outcome, err := ff.queryMetricsStatus(ctx)
		switch outcome {
		case metricsStatusOn:
			ff.metricsMu.Lock()
			if !ff.metricsClosed {
				ff.metricsState = metricsStatusOn
			}
			closed = ff.metricsClosed
			ff.metricsMu.Unlock()
			if !closed {
				ff.startMetricsTask()
			}
			return
		case metricsStatusOff:
			ff.metricsMu.Lock()
			if !ff.metricsClosed {
				ff.metricsState = metricsStatusOff
			}
			ff.metricsMu.Unlock()
			return
		}

		if ctx.Err() != nil {
			return
		}

		wait := backoff/2 + rand.N(backoff/2+1)
		slog.WarnContext(ctx, "flaguinho: metrics status check failed", "error", err, "retry_in", wait)
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

func (ff *FeatureFlagSDK) queryMetricsStatus(ctx context.Context) (metricsState, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/featureflag/%s/metrics/status", ff.host, ff.project), nil)
	if err != nil {
		return metricsStatusUnknown, err
	}
	if ff.token != "" {
		req.Header.Set("Authorization", ff.token)
	}

	resp, err := ff.client.Do(req)
	if err != nil {
		return metricsStatusUnknown, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return metricsStatusUnknown, err
	}

	switch resp.StatusCode {
	case http.StatusOK:
		var payload metricsStatusReply
		if json.Unmarshal(body, &payload) == nil && payload.Enabled {
			return metricsStatusOn, nil
		}
		return metricsStatusUnknown, fmt.Errorf("metrics status not confirmed")
	case http.StatusNotFound:
		if strings.TrimSpace(string(body)) == "metrics_disabled" {
			return metricsStatusOff, nil
		}
		return metricsStatusUnknown, fmt.Errorf("unexpected status %d on metrics status", resp.StatusCode)
	case http.StatusUnauthorized, http.StatusForbidden:
		slog.Error("flaguinho: metrics status refused", "status", resp.StatusCode)
		return metricsStatusOff, nil
	default:
		return metricsStatusUnknown, fmt.Errorf("unexpected status %d on metrics status", resp.StatusCode)
	}
}

func (ff *FeatureFlagSDK) startMetricsTask() {
	ff.metricsMu.Lock()
	defer ff.metricsMu.Unlock()
	if ff.metricsClosed || ff.metricsTaskStarted || ff.metricsState != metricsStatusOn {
		return
	}
	ff.metricsTaskStarted = true
	ff.metricsStop = make(chan struct{})
	ff.metricsDone = make(chan struct{})
	taskCtx, cancel := context.WithCancel(context.Background())
	ff.metricsTaskCancel = cancel
	go ff.runMetricsTask(taskCtx)
}

func (ff *FeatureFlagSDK) runMetricsTask(ctx context.Context) {
	defer close(ff.metricsDone)

	interval := ff.metricsInterval
	if interval <= 0 {
		interval = defaultMetricsInterval
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ff.metricsStop:
			return
		case <-ticker.C:
			ff.flushMetrics(ctx, false)
			ff.logLossesIfAny()
		}
	}
}

func (ff *FeatureFlagSDK) stopMetricsTask(ctx context.Context) error {
	ff.metricsMu.Lock()
	started := ff.metricsTaskStarted
	stop := ff.metricsStop
	done := ff.metricsDone
	cancel := ff.metricsTaskCancel
	ff.metricsMu.Unlock()
	if !started {
		return nil
	}

	ff.metricsStopOnce.Do(func() {
		if cancel != nil {
			cancel()
		}
		close(stop)
	})

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Close stops the metrics Task and sends the remaining buffer with ctx.
func (ff *FeatureFlagSDK) Close(ctx context.Context) error {
	ff.metricsMu.Lock()
	alreadyClosed := ff.metricsClosed
	active := ff.metricsState == metricsStatusOn && !alreadyClosed
	ff.metricsClosed = true
	ff.metricsMu.Unlock()
	if alreadyClosed {
		return nil
	}

	if err := ff.stopMetricsTask(ctx); err != nil {
		if active {
			ff.dropUnsent()
			ff.logLossesIfAny()
		}
		return err
	}
	if !active {
		return nil
	}

	if err := ctx.Err(); err != nil {
		ff.dropUnsent()
		ff.logLossesIfAny()
		return err
	}

	if err := ff.flushMetrics(ctx, true); err != nil {
		ff.dropUnsent()
		ff.logLossesIfAny()
		return err
	}

	ff.logLossesIfAny()
	return nil
}

func (ff *FeatureFlagSDK) dropUnsent() {
	ff.metricsMu.Lock()
	defer ff.metricsMu.Unlock()
	ff.noteLossesLocked(ff.metricsBuf)
	ff.metricsBuf = nil
}

func (ff *FeatureFlagSDK) flushMetrics(ctx context.Context, retryTemporary bool) error {
	batchLimit := maxMetricsBatchEvents
	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		ff.metricsMu.Lock()
		active := ff.metricsState == metricsStatusOn
		ff.metricsMu.Unlock()
		if !active {
			return nil
		}

		batch, ok := ff.takeBatch(batchLimit)
		if !ok {
			return nil
		}

		switch ff.postMetrics(ctx, batch) {
		case metricsSendAccepted:
			continue
		case metricsSendTemporary:
			ff.returnBatch(batch)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if !retryTemporary {
				return nil
			}
			if err := waitMetricsRetry(ctx); err != nil {
				return err
			}
		case metricsSendTooLarge:
			ff.discardBatch(batch)
			if batchLimit > 1 {
				batchLimit = max(1, batchLimit/2)
			}
		case metricsSendDisabled:
			ff.stopCollection("metrics_disabled")
			return nil
		case metricsSendUnauthorized:
			ff.stopCollection("unauthorized")
			return nil
		default:
			ff.discardBatch(batch)
		}
	}
}

func waitMetricsRetry(ctx context.Context) error {
	timer := time.NewTimer(metricsInitialBackoff)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (ff *FeatureFlagSDK) takeBatch(limit int) ([]metricEvent, bool) {
	ff.metricsMu.Lock()
	defer ff.metricsMu.Unlock()

	for len(ff.metricsBuf) > 0 {
		n := limit
		if n > len(ff.metricsBuf) {
			n = len(ff.metricsBuf)
		}
		if n > maxMetricsBatchEvents {
			n = maxMetricsBatchEvents
		}

		for n > 0 {
			batch := append([]metricEvent(nil), ff.metricsBuf[:n]...)
			body, err := json.Marshal(metricsBatch{Events: batch})
			if err != nil {
				return nil, false
			}
			if len(body) <= maxMetricsBodyBytes {
				ff.metricsBuf = append([]metricEvent(nil), ff.metricsBuf[n:]...)
				return batch, true
			}
			n--
		}

		lost := ff.metricsBuf[0]
		ff.metricsBuf = append([]metricEvent(nil), ff.metricsBuf[1:]...)
		ff.noteLossLocked(lost)
	}
	return nil, false
}

func (ff *FeatureFlagSDK) returnBatch(batch []metricEvent) {
	ff.metricsMu.Lock()
	defer ff.metricsMu.Unlock()

	if ff.metricsClosed || ff.metricsState != metricsStatusOn {
		ff.noteLossesLocked(batch)
		return
	}

	room := ff.metricsLimit - len(ff.metricsBuf)
	if room < 0 {
		room = 0
	}
	if room > len(batch) {
		room = len(batch)
	}
	kept := batch[:room]
	dropped := batch[room:]
	ff.metricsBuf = append(append([]metricEvent(nil), kept...), ff.metricsBuf...)
	ff.noteLossesLocked(dropped)
}

func (ff *FeatureFlagSDK) discardBatch(batch []metricEvent) {
	ff.metricsMu.Lock()
	defer ff.metricsMu.Unlock()
	ff.noteLossesLocked(batch)
}

func (ff *FeatureFlagSDK) stopCollection(reason string) {
	ff.metricsMu.Lock()
	defer ff.metricsMu.Unlock()
	ff.noteLossesLocked(ff.metricsBuf)
	ff.metricsBuf = nil
	ff.metricsState = metricsStatusOff
	slog.Error("flaguinho: metrics collection stopped", "reason", reason)
}

func (ff *FeatureFlagSDK) postMetrics(ctx context.Context, batch []metricEvent) metricsSendResult {
	body, err := json.Marshal(metricsBatch{Events: batch})
	if err != nil {
		return metricsSendPermanent
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/featureflag/%s/metrics", ff.host, ff.project), bytes.NewReader(body))
	if err != nil {
		return metricsSendTemporary
	}
	req.Header.Set("Content-Type", "application/json")
	if ff.token != "" {
		req.Header.Set("Authorization", ff.token)
	}

	resp, err := ff.client.Do(req)
	if err != nil {
		return metricsSendTemporary
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	switch {
	case resp.StatusCode == http.StatusAccepted:
		return metricsSendAccepted
	case resp.StatusCode == http.StatusRequestTimeout || resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500:
		return metricsSendTemporary
	case resp.StatusCode == http.StatusRequestEntityTooLarge:
		return metricsSendTooLarge
	case resp.StatusCode == http.StatusNotFound && strings.TrimSpace(string(respBody)) == "metrics_disabled":
		return metricsSendDisabled
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return metricsSendUnauthorized
	default:
		return metricsSendPermanent
	}
}

func (ff *FeatureFlagSDK) logLossesIfAny() {
	ff.metricsMu.Lock()
	losses := ff.metricsLosses
	samples := append([]metricEvent(nil), ff.metricsSamples...)
	ff.metricsLosses = 0
	ff.metricsSamples = nil
	ff.metricsMu.Unlock()

	if losses == 0 {
		return
	}
	slog.Error("flaguinho: metrics lost", "count", losses, "samples", samples)
}
