package auth

import (
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"
)

func TestLoginLimiter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		limiter := newLoginLimiter()
		r := httptest.NewRequest("POST", "/auth/login", nil)
		alice, bob := loginKey(r, "alice@example.com"), loginKey(r, "bob@example.com")

		for range maxLoginAttempts {
			if !limiter.allow(alice) {
				t.Fatal("attempt within the limit was blocked")
			}
		}
		if limiter.allow(alice) {
			t.Error("attempt over the limit was allowed")
		}
		if !limiter.allow(bob) {
			t.Error("another account was blocked")
		}

		time.Sleep(loginWindow + time.Second)
		if !limiter.allow(alice) {
			t.Error("still blocked after the window")
		}
		if len(limiter.attempts) != 1 {
			t.Errorf("%d entries kept, want expired ones swept", len(limiter.attempts))
		}

		limiter.reset(alice)
		if len(limiter.attempts) != 0 {
			t.Error("reset kept the entry")
		}
	})
}
