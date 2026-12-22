package errorutils

import (
	"errors"

	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWriteHTTP(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{"not found", NewNotFoundError("user"), 404, "not found user"},
		{"wrapped conflict", errors.Join(errors.New("save"), NewConflictError("user")), 409, "conflict user"},
		{"validation", NewValidationError("bad"), 400, "bad"},
		{"body too large", &http.MaxBytesError{Limit: 1}, 413, "request body too large"},
		{"unknown error hides the detail", errors.New("mongodb://secret"), 500, "internal server error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			WriteHTTP(rec, httptest.NewRequest("GET", "/", nil), tt.err)
			if body := strings.TrimSpace(rec.Body.String()); rec.Code != tt.wantStatus || body != tt.wantBody {
				t.Errorf("got %d %q, want %d %q", rec.Code, body, tt.wantStatus, tt.wantBody)
			}
		})
	}
}
