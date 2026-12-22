package poll

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"time"
)

const (
	RequestTimeout  = 10 * time.Second
	DefaultInterval = 60 * time.Second

	initialBackoff = time.Second
	maxBackoff     = 30 * time.Second
)

type StatusError struct {
	Code int
	Path string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("unexpected status %d %s on get %s", e.Code, http.StatusText(e.Code), e.Path)
}

func mayRecoverByWaiting(err error) bool {
	var status *StatusError
	if !errors.As(err, &status) {
		return true
	}
	return status.Code >= 500 || status.Code == http.StatusTooManyRequests || status.Code == http.StatusRequestTimeout
}

func Retry(ctx context.Context, load func() error) error {
	for backoff := initialBackoff; ; backoff = min(backoff*2, maxBackoff) {
		err := load()
		if err == nil || !mayRecoverByWaiting(err) {
			return err
		}

		wait := backoff/2 + rand.N(backoff/2)
		slog.WarnContext(ctx, "flaguinho: initial load failed", "error", err, "retry_in", wait)

		select {
		case <-ctx.Done():
			return errors.Join(ctx.Err(), err)
		case <-time.After(wait):
		}
	}
}

func Every(ctx context.Context, interval time.Duration, refresh func() error) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := refresh(); err != nil {
				slog.WarnContext(ctx, "flaguinho: refresh failed, keeping the last values", "error", err)
			}
		}
	}
}
