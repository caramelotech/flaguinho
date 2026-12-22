package poll

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestRetry(t *testing.T) {
	t.Run("retries network and server errors until it succeeds", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			results := []error{errors.New("connection refused"), &StatusError{Code: 503}, nil}
			calls := 0
			err := Retry(t.Context(), func() error {
				calls++
				return results[calls-1]
			})
			if err != nil || calls != 3 {
				t.Errorf("Retry() = %v after %d calls, want nil after 3", err, calls)
			}
		})
	})

	t.Run("gives up at once on a client error", func(t *testing.T) {
		calls := 0
		err := Retry(t.Context(), func() error {
			calls++
			return &StatusError{Code: 401}
		})
		if err == nil || calls != 1 {
			t.Errorf("Retry() = %v after %d calls, want an error after 1", err, calls)
		}
	})

	t.Run("stops when the context is done", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
			defer cancel()
			err := Retry(ctx, func() error { return errors.New("down") })
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("Retry() = %v, want DeadlineExceeded", err)
			}
		})
	})
}

func TestEvery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute+time.Second)
		defer cancel()

		calls := 0
		Every(ctx, time.Minute, func() error {
			calls++
			return errors.New("server down")
		})
		if calls != 3 {
			t.Errorf("refresh ran %d times in 3 minutes, want 3 despite the errors", calls)
		}
	})
}
