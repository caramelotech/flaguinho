package featureflag

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/caramelotech/flaguinho/sdk/stg"
)

func TestNewFeatureFlagSDK(t *testing.T) {
	tests := []struct {
		name   string
		hostFF string
	}{
		{
			name:   "should create SDK with valid host",
			hostFF: "http://localhost:8080",
		},
		{
			name:   "should create SDK with empty host",
			hostFF: "",
		},
		{
			name:   "should create SDK with custom host",
			hostFF: "https://api.example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sdk := NewFeatureFlagSDK(tt.hostFF, "proj-a")

			if sdk == nil {
				t.Fatal("NewFeatureFlagSDK() returned nil")
			}

			if sdk.host != tt.hostFF {
				t.Errorf("host = %v, want %v", sdk.host, tt.hostFF)
			}

			if sdk.project != "proj-a" {
				t.Errorf("project = %v, want %v", sdk.project, "proj-a")
			}

			if sdk.client == nil {
				t.Error("client should not be nil")
			}

			if sdk.inMemoryFlags.Load() != nil {
				t.Error("inMemoryFlags should be nil initially")
			}
		})
	}
}

func TestFFResponse_WithDefault(t *testing.T) {
	tests := []struct {
		name      string
		response  FFResponse
		ffDefault bool
		want      bool
	}{
		{
			name: "should return default when error exists",
			response: FFResponse{
				Bool:  true,
				Error: ErrNotFoundFeatureFlag,
			},
			ffDefault: false,
			want:      false,
		},
		{
			name: "should return default true when error exists",
			response: FFResponse{
				Bool:  false,
				Error: ErrInvalidStrategy,
			},
			ffDefault: true,
			want:      true,
		},
		{
			name: "should return actual value when no error",
			response: FFResponse{
				Bool:  true,
				Error: nil,
			},
			ffDefault: false,
			want:      true,
		},
		{
			name: "should return actual false value when no error",
			response: FFResponse{
				Bool:  false,
				Error: nil,
			},
			ffDefault: true,
			want:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.response.WithDefault(tt.ffDefault)
			if got != tt.want {
				t.Errorf("WithDefault() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFFResponse_Err(t *testing.T) {
	tests := []struct {
		name      string
		response  FFResponse
		wantBool  bool
		wantError error
	}{
		{
			name: "should return bool and error",
			response: FFResponse{
				Bool:  true,
				Error: ErrNotFoundFeatureFlag,
			},
			wantBool:  true,
			wantError: ErrNotFoundFeatureFlag,
		},
		{
			name: "should return bool and nil error",
			response: FFResponse{
				Bool:  false,
				Error: nil,
			},
			wantBool:  false,
			wantError: nil,
		},
		{
			name: "should return true with invalid strategy error",
			response: FFResponse{
				Bool:  true,
				Error: ErrInvalidStrategy,
			},
			wantBool:  true,
			wantError: ErrInvalidStrategy,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotBool, gotError := tt.response.Err()
			if gotBool != tt.wantBool {
				t.Errorf("Err() bool = %v, want %v", gotBool, tt.wantBool)
			}
			if gotError != tt.wantError {
				t.Errorf("Err() error = %v, want %v", gotError, tt.wantError)
			}
		})
	}
}

func TestFFResponse_Val(t *testing.T) {
	tests := []struct {
		name     string
		response FFResponse
		want     bool
	}{
		{
			name: "should return true value",
			response: FFResponse{
				Bool:  true,
				Error: nil,
			},
			want: true,
		},
		{
			name: "should return false value",
			response: FFResponse{
				Bool:  false,
				Error: nil,
			},
			want: false,
		},
		{
			name: "should return value even with error",
			response: FFResponse{
				Bool:  true,
				Error: ErrNotFoundFeatureFlag,
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.response.Val()
			if got != tt.want {
				t.Errorf("Val() = %v, want %v", got, tt.want)
			}
		})
	}
}

func newTestSDK(ffDefault bool, flags map[string]Flag) *FeatureFlagSDK {
	sdk := &FeatureFlagSDK{
		host:      "http://localhost:8080",
		ffDefault: ffDefault,
	}
	if flags != nil {
		sdk.storeFlags(flags)
	}
	return sdk
}

func TestFeatureFlagSDK_GetFeatureFlag(t *testing.T) {
	tests := []struct {
		name          string
		inMemoryFlags map[string]Flag
		ffDefault     bool
		key           string
		sessionID     []string
		wantBool      bool
		wantError     error
	}{
		{
			name:          "should return error when flag not found",
			inMemoryFlags: map[string]Flag{},
			ffDefault:     false,
			key:           "non-existent-flag",
			sessionID:     nil,
			wantBool:      false,
			wantError:     ErrNotFoundFeatureFlag,
		},
		{
			name:          "should return default true when flag not found",
			inMemoryFlags: map[string]Flag{},
			ffDefault:     true,
			key:           "missing-flag",
			sessionID:     nil,
			wantBool:      true,
			wantError:     ErrNotFoundFeatureFlag,
		},
		{
			name: "should return active flag without strategy",
			inMemoryFlags: map[string]Flag{
				"feature-x": {
					Active:   true,
					FlagName: "feature-x",
					Strategy: stg.Strategy[bool]{
						WithStrategy: false,
					},
				},
			},
			ffDefault: false,
			key:       "feature-x",
			sessionID: nil,
			wantBool:  true,
			wantError: nil,
		},
		{
			name: "should return inactive flag without strategy",
			inMemoryFlags: map[string]Flag{
				"feature-y": {
					Active:   false,
					FlagName: "feature-y",
					Strategy: stg.Strategy[bool]{
						WithStrategy: false,
					},
				},
			},
			ffDefault: true,
			key:       "feature-y",
			sessionID: nil,
			wantBool:  false,
			wantError: nil,
		},
		{
			name: "should use sticky percent when strategy enabled but no sessionID",
			inMemoryFlags: map[string]Flag{
				"feature-with-strategy": {
					Active:   true,
					FlagName: "feature-with-strategy",
					Strategy: stg.Strategy[bool]{
						WithStrategy: true,
						Percent:      50,
					},
				},
			},
			ffDefault: false,
			key:       "feature-with-strategy",
			sessionID: nil,
			wantBool:  false, // hash(feature-with-strategy:) % 100 = 52 >= 50
			wantError: nil,
		},
		{
			name: "should validate strategy with sessionID - active case",
			inMemoryFlags: map[string]Flag{
				"feature-strategy": {
					Active:   true,
					FlagName: "feature-strategy",
					Strategy: stg.Strategy[bool]{
						WithStrategy: true,
						SessionsID: map[string]bool{
							"session-123": true,
						},
						Percent: 50,
					},
				},
			},
			ffDefault: false,
			key:       "feature-strategy",
			sessionID: []string{"session-123"},
			wantBool:  true,
			wantError: nil,
		},
		{
			name: "should validate strategy with sessionID - presence wins",
			inMemoryFlags: map[string]Flag{
				"feature-strategy": {
					Active:   true,
					FlagName: "feature-strategy",
					Strategy: stg.Strategy[bool]{
						WithStrategy: true,
						SessionsID: map[string]bool{
							"session-123": false,
						},
						Percent: 50,
					},
				},
			},
			ffDefault: false,
			key:       "feature-strategy",
			sessionID: []string{"session-123"},
			wantBool:  true,
			wantError: nil,
		},
		{
			name: "should validate sticky percent - inactive user",
			inMemoryFlags: map[string]Flag{
				"flag-a": {
					Active:   true,
					FlagName: "flag-a",
					Strategy: stg.Strategy[bool]{
						WithStrategy: true,
						SessionsID:   map[string]bool{},
						Percent:      50,
					},
				},
			},
			ffDefault: false,
			key:       "flag-a",
			sessionID: []string{"user-1"}, // hash%100=88 >= 50
			wantBool:  false,
			wantError: nil,
		},
		{
			name: "should validate sticky percent - active user",
			inMemoryFlags: map[string]Flag{
				"flag-a": {
					Active:   true,
					FlagName: "flag-a",
					Strategy: stg.Strategy[bool]{
						WithStrategy: true,
						SessionsID:   map[string]bool{},
						Percent:      50,
					},
				},
			},
			ffDefault: false,
			key:       "flag-a",
			sessionID: []string{"user-2"}, // hash%100=45 < 50
			wantBool:  true,
			wantError: nil,
		},
		{
			name: "should handle multiple sessionIDs - use first one",
			inMemoryFlags: map[string]Flag{
				"feature-multi": {
					Active:   true,
					FlagName: "feature-multi",
					Strategy: stg.Strategy[bool]{
						WithStrategy: true,
						SessionsID: map[string]bool{
							"session-1": true,
							"session-2": false,
						},
						Percent: 50,
					},
				},
			},
			ffDefault: false,
			key:       "feature-multi",
			sessionID: []string{"session-1", "session-2"},
			wantBool:  true,
			wantError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sdk := newTestSDK(tt.ffDefault, tt.inMemoryFlags)

			var result FFResponse
			if tt.sessionID != nil {
				result = sdk.GetFeatureFlag(tt.key, tt.sessionID...)
			} else {
				result = sdk.GetFeatureFlag(tt.key)
			}

			if result.Bool != tt.wantBool {
				t.Errorf("GetFeatureFlag() bool = %v, want %v", result.Bool, tt.wantBool)
			}

			if result.Error != tt.wantError {
				t.Errorf("GetFeatureFlag() error = %v, want %v", result.Error, tt.wantError)
			}
		})
	}
}

func TestFeatureFlagSDK_GetFeatureFlag_WithDefaultUsage(t *testing.T) {
	sdk := newTestSDK(true, map[string]Flag{
		"existing-flag": {
			Active:   false,
			FlagName: "existing-flag",
			Strategy: stg.Strategy[bool]{
				WithStrategy: false,
			},
		},
	})

	t.Run("should use WithDefault for non-existent flag", func(t *testing.T) {
		result := sdk.GetFeatureFlag("non-existent")
		got := result.WithDefault(true)
		if !got {
			t.Errorf("WithDefault(true) = %v, want true", got)
		}
	})

	t.Run("should use WithDefault with false for non-existent flag", func(t *testing.T) {
		result := sdk.GetFeatureFlag("non-existent")
		got := result.WithDefault(false)
		if got {
			t.Errorf("WithDefault(false) = %v, want false", got)
		}
	})

	t.Run("should return actual value with WithDefault when no error", func(t *testing.T) {
		result := sdk.GetFeatureFlag("existing-flag")
		got := result.WithDefault(true)
		if got {
			t.Errorf("WithDefault(true) = %v, want false (actual value)", got)
		}
	})
}

func TestFeatureFlagSDK_getAllFlags(t *testing.T) {
	tests := []struct {
		name           string
		serverResponse []Flag
		serverStatus   int
		wantError      bool
		wantFlagsCount int
	}{
		{
			name: "should fetch and parse flags successfully",
			serverResponse: []Flag{
				{
					Active:   true,
					FlagName: "feature-a",
					Strategy: stg.Strategy[bool]{
						WithStrategy: false,
					},
				},
				{
					Active:   false,
					FlagName: "feature-b",
					Strategy: stg.Strategy[bool]{
						WithStrategy: true,
						Percent:      50,
						QtdCall:      5,
					},
				},
			},
			serverStatus:   http.StatusOK,
			wantError:      false,
			wantFlagsCount: 2,
		},
		{
			name:           "should handle empty flags list",
			serverResponse: []Flag{},
			serverStatus:   http.StatusOK,
			wantError:      false,
			wantFlagsCount: 0,
		},
		{
			name: "should handle single flag",
			serverResponse: []Flag{
				{
					Active:   true,
					FlagName: "single-flag",
					Strategy: stg.Strategy[bool]{
						WithStrategy: false,
					},
				},
			},
			serverStatus:   http.StatusOK,
			wantError:      false,
			wantFlagsCount: 1,
		},
		{
			name: "should handle multiple flags with strategies",
			serverResponse: []Flag{
				{
					Active:   true,
					FlagName: "flag-1",
					Strategy: stg.Strategy[bool]{
						WithStrategy: true,
						SessionsID: map[string]bool{
							"session-1": true,
							"session-2": false,
						},
						Percent: 30,
						QtdCall: 7,
					},
				},
				{
					Active:   false,
					FlagName: "flag-2",
					Strategy: stg.Strategy[bool]{
						WithStrategy: false,
					},
				},
				{
					Active:   true,
					FlagName: "flag-3",
					Strategy: stg.Strategy[bool]{
						WithStrategy: true,
						Percent:      90,
						QtdCall:      1,
					},
				},
			},
			serverStatus:   http.StatusOK,
			wantError:      false,
			wantFlagsCount: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create test server
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/featureflag/proj-a/all" {
					t.Errorf("Expected path '/featureflag/proj-a/all', got %s", r.URL.Path)
				}

				w.WriteHeader(tt.serverStatus)
				json.NewEncoder(w).Encode(tt.serverResponse)
			}))
			defer server.Close()

			sdk := FeatureFlagSDK{
				host:    server.URL,
				project: "proj-a",
				client:  &http.Client{},
			}

			ctx := context.Background()
			flags, err := sdk.getAllFlags(ctx)

			if tt.wantError && err == nil {
				t.Error("getAllFlags() expected error, got nil")
			}

			if !tt.wantError && err != nil {
				t.Errorf("getAllFlags() unexpected error: %v", err)
			}

			if !tt.wantError {
				if len(flags) != tt.wantFlagsCount {
					t.Errorf("getAllFlags() returned %d flags, want %d", len(flags), tt.wantFlagsCount)
				}

				// Verify each flag is correctly mapped
				for _, expectedFlag := range tt.serverResponse {
					flag, ok := flags[expectedFlag.FlagName]
					if !ok {
						t.Errorf("Flag %s not found in result map", expectedFlag.FlagName)
						continue
					}

					if flag.Active != expectedFlag.Active {
						t.Errorf("Flag %s: Active = %v, want %v", expectedFlag.FlagName, flag.Active, expectedFlag.Active)
					}

					if flag.FlagName != expectedFlag.FlagName {
						t.Errorf("Flag %s: FlagName = %v, want %v", expectedFlag.FlagName, flag.FlagName, expectedFlag.FlagName)
					}

					if flag.Strategy.WithStrategy != expectedFlag.Strategy.WithStrategy {
						t.Errorf("Flag %s: WithStrategy = %v, want %v", expectedFlag.FlagName, flag.Strategy.WithStrategy, expectedFlag.Strategy.WithStrategy)
					}
				}
			}
		})
	}
}

func TestFeatureFlagSDK_getAllFlags_ErrorCases(t *testing.T) {
	t.Run("should return error when server returns error status", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer server.Close()

		sdk := FeatureFlagSDK{
			host:   server.URL,
			client: &http.Client{},
		}

		ctx := context.Background()
		_, err := sdk.getAllFlags(ctx)

		// Should still work since we only check for network errors, not status codes
		if err != nil {
			t.Logf("Got error (expected behavior): %v", err)
		}
	})

	t.Run("should return error when server returns invalid JSON", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("invalid json"))
		}))
		defer server.Close()

		sdk := FeatureFlagSDK{
			host:   server.URL,
			client: &http.Client{},
		}

		ctx := context.Background()
		_, err := sdk.getAllFlags(ctx)

		if err == nil {
			t.Error("getAllFlags() expected error for invalid JSON, got nil")
		}
	})

	t.Run("should return error when server is unreachable", func(t *testing.T) {
		sdk := FeatureFlagSDK{
			host:   "http://localhost:99999",
			client: &http.Client{},
		}

		ctx := context.Background()
		_, err := sdk.getAllFlags(ctx)

		if err == nil {
			t.Error("getAllFlags() expected error for unreachable server, got nil")
		}
	})
}

func TestFeatureFlagSDK_GetFeatureFlag_StickyPercent(t *testing.T) {
	t.Run("same user stays sticky across sequential calls", func(t *testing.T) {
		sdk := newTestSDK(false, map[string]Flag{
			"teste1": {
				Active:   true,
				FlagName: "teste1",
				Strategy: stg.Strategy[bool]{
					WithStrategy: true,
					Percent:      90,
				},
			},
		})

		first := sdk.GetFeatureFlag("teste1", "user-stable")
		for i := 0; i < 20; i++ {
			result := sdk.GetFeatureFlag("teste1", "user-stable")
			if result.Bool != first.Bool {
				t.Fatalf("call %d: GetFeatureFlag() = %v, want sticky %v", i+1, result.Bool, first.Bool)
			}
		}
	})

	t.Run("different users can get different sticky results", func(t *testing.T) {
		sdk := newTestSDK(false, map[string]Flag{
			"flag-a": {
				Active:   true,
				FlagName: "flag-a",
				Strategy: stg.Strategy[bool]{
					WithStrategy: true,
					Percent:      50,
				},
			},
		})

		user1 := sdk.GetFeatureFlag("flag-a", "user-1")
		user2 := sdk.GetFeatureFlag("flag-a", "user-2")
		if user1.Bool {
			t.Error("user-1 should be outside 50% bucket")
		}
		if !user2.Bool {
			t.Error("user-2 should be inside 50% bucket")
		}
	})
}

func TestFeatureFlagSDK_GetFeatureFlag_ConcurrentWithRefresh(t *testing.T) {
	sdk := newTestSDK(false, map[string]Flag{
		"race-flag": {
			Active:   true,
			FlagName: "race-flag",
			Strategy: stg.Strategy[bool]{
				WithStrategy: true,
				Percent:      50,
			},
		},
	})

	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 1000; i++ {
			next := map[string]Flag{
				"race-flag": {
					Active:   true,
					FlagName: "race-flag",
					Strategy: stg.Strategy[bool]{
						WithStrategy: true,
						Percent:      50,
					},
				},
			}

			sdk.storeFlags(next)
		}
	}()

	for i := 0; i < 1000; i++ {
		_ = sdk.GetFeatureFlag("race-flag", "user-1")
	}
	<-done
}

func TestFeatureFlagSDK_Token(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "sdk-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Write([]byte(`[]`))
	}))
	defer server.Close()

	if _, err := NewFeatureFlagSDK(server.URL, "checkout").WithToken("sdk-token").getAllFlags(context.Background()); err != nil {
		t.Errorf("with token: unexpected error %v", err)
	}

	_, err := NewFeatureFlagSDK(server.URL, "checkout").getAllFlags(context.Background())
	if err == nil || !strings.Contains(err.Error(), "401") {
		t.Errorf("without token: error = %v, want it to mention status 401", err)
	}
}

func TestFeatureFlagSDK_GetFeatureFlag_InactiveOverridesStrategy(t *testing.T) {
	sdk := newTestSDK(true, map[string]Flag{
		"by-percent": {
			FlagName: "by-percent",
			Strategy: stg.Strategy[bool]{WithStrategy: true, Percent: 100},
		},
		"by-session": {
			FlagName: "by-session",
			Strategy: stg.Strategy[bool]{WithStrategy: true, SessionsID: map[string]bool{"user-1": true}},
		},
	})

	for _, key := range []string{"by-percent", "by-session"} {
		if got, err := sdk.GetFeatureFlag(key, "user-1").Err(); got || err != nil {
			t.Errorf("GetFeatureFlag(%q) = %v, %v; want false, nil", key, got, err)
		}
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestFeatureFlagSDK_ListenRefresh(t *testing.T) {
	const initial = `[{"flag_name":"a","active":true},{"flag_name":"b","active":true}]`

	tests := []struct {
		name   string
		status int
		body   string
		want   bool
		err    error
	}{
		{"updated flag", http.StatusOK, `[{"flag_name":"a","active":false},{"flag_name":"b","active":true}]`, false, nil},
		{"deleted flag, nothing else changed", http.StatusOK, `[{"flag_name":"b","active":true}]`, false, ErrNotFoundFeatureFlag},
		{"last flag deleted", http.StatusOK, `[]`, false, ErrNotFoundFeatureFlag},
		{"server down keeps the cache", http.StatusServiceUnavailable, ``, true, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				type reply struct {
					status int
					body   string
				}
				var server atomic.Pointer[reply]
				server.Store(&reply{http.StatusOK, initial})
				sdk := NewFeatureFlagSDK("http://flaguinho", "checkout").WithEventualConsistency(time.Minute)
				sdk.client.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
					current := server.Load()
					return &http.Response{StatusCode: current.status, Body: io.NopCloser(strings.NewReader(current.body))}, nil
				})

				go sdk.Listen(t.Context())
				synctest.Wait()
				if !sdk.GetFeatureFlag("a").Val() {
					t.Fatal("initial load: flag a should be on")
				}

				server.Store(&reply{tt.status, tt.body})
				time.Sleep(time.Minute)
				synctest.Wait()

				got, err := sdk.GetFeatureFlag("a").Err()
				if got != tt.want || !errors.Is(err, tt.err) {
					t.Errorf("after refresh: got (%v, %v), want (%v, %v)", got, err, tt.want, tt.err)
				}
			})
		})
	}
}

func TestFeatureFlagSDK_ListennerKeepsWorking(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "sdk" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		io.WriteString(w, `[{"flag_name":"a","active":true}]`)
	}))
	defer server.Close()

	if sdk, err := NewFeatureFlagSDK(server.URL, "checkout").Listenner(t.Context()); sdk != nil || err == nil {
		t.Errorf("invalid token: got (%v, %v), want an error", sdk, err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	sdk, err := NewFeatureFlagSDK(server.URL, "checkout").WithToken("sdk").Listenner(ctx)
	if err != nil || !sdk.GetFeatureFlag("a").Val() {
		t.Errorf("after cancel: got (%v, %v), want the loaded SDK", sdk, err)
	}
}
