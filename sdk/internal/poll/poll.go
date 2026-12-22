// Package poll holds what both SDKs need to load data from an unreliable server.
package poll

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"time"
)

// RequestTimeout bounds each request, so a hung server cannot freeze polling.
const RequestTimeout = 10 * time.Second

const (
	initialBackoff = time.Second
	maxBackoff     = 30 * time.Second
)

// StatusError is a response with a status other than 200.
type StatusError struct {
	Code int
	Path string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("unexpected status %d %s on get %s", e.Code, http.StatusText(e.Code), e.Path)
}

// retryable is false for client errors (e.g. a wrong token), which waiting does not fix.
func retryable(err error) bool {
	var status *StatusError
	if !errors.As(err, &status) {
		return true
	}
	return status.Code >= 500 || status.Code == http.StatusTooManyRequests || status.Code == http.StatusRequestTimeout
}

// Retry calls load until it succeeds, fails with a non-retryable error or ctx is
// done, waiting between attempts with exponential backoff and jitter.
func Retry(ctx context.Context, load func() error) error {
	for backoff := initialBackoff; ; backoff = min(backoff*2, maxBackoff) {
		err := load()
		if err == nil || !retryable(err) {
			return err
		}

		wait := backoff/2 + rand.N(backoff/2)
		fmt.Printf("error on initial load, retrying in %v: %v\n", wait.Round(time.Millisecond), err)

		select {
		case <-ctx.Done():
			return errors.Join(ctx.Err(), err)
		case <-time.After(wait):
		}
	}
}
