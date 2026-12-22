package health

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"
)

func TestReady(t *testing.T) {
	for want, dbErr := range map[int]error{200: nil, 503: errors.New("down")} {
		rec := httptest.NewRecorder()
		NewHandler(func(context.Context) error { return dbErr }).Ready(rec, httptest.NewRequest("GET", "/ready", nil))
		if rec.Code != want {
			t.Errorf("Ready() with error %v = %d, want %d", dbErr, rec.Code, want)
		}
	}
}
