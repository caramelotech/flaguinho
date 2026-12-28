package featureflag

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/caramelotech/flaguinho/sdk/internal/poll"
)

type FeatureFlagSDK struct {
	host      string
	project   string
	token     string
	client    *http.Client
	ffDefault bool

	refreshInterval time.Duration
	inMemoryFlags   atomic.Pointer[map[string]Flag]

	metricsMu          sync.Mutex
	metricsBuf         []metricEvent
	metricsLimit       int
	metricsInterval    time.Duration
	metricsState       metricsState
	metricsLosses      int
	metricsSamples     []metricEvent
	metricsStop        chan struct{}
	metricsDone        chan struct{}
	metricsStopOnce    sync.Once
	metricsTaskCancel  context.CancelFunc
	metricsTaskStarted bool
	metricsClosed      bool
}

func NewFeatureFlagSDK(hostFF string, project string) *FeatureFlagSDK {
	return &FeatureFlagSDK{
		client:          &http.Client{Timeout: poll.RequestTimeout},
		host:            hostFF,
		project:         project,
		refreshInterval: poll.DefaultInterval,
		metricsLimit:    metricsBufferLimitFromEnv(),
		metricsInterval: metricsIntervalFromEnv(),
	}
}

func (ff *FeatureFlagSDK) WithEventualConsistency(interval time.Duration) *FeatureFlagSDK {
	ff.refreshInterval = interval
	return ff
}

func (ff *FeatureFlagSDK) WithToken(sdkClientToken string) *FeatureFlagSDK {
	ff.token = sdkClientToken
	return ff
}

func (ff *FeatureFlagSDK) storeFlags(flags map[string]Flag) {
	ff.inMemoryFlags.Store(&flags)
}

func (ff *FeatureFlagSDK) loadFlags() map[string]Flag {
	if p := ff.inMemoryFlags.Load(); p != nil {
		return *p
	}
	return nil
}

// Listen keeps the flags in memory up to date and blocks until ctx is cancelled.
func (ff *FeatureFlagSDK) Listen(ctx context.Context) error {
	if err := poll.Retry(ctx, func() error { return ff.refreshFlags(ctx) }); err != nil {
		return err
	}

	go ff.confirmMetrics(ctx)

	poll.Every(ctx, ff.refreshInterval, func() error { return ff.refreshFlags(ctx) })
	return nil
}

// Deprecated: use Listen.
func (ff *FeatureFlagSDK) Listenner(ctx context.Context) (*FeatureFlagSDK, error) {
	if err := ff.Listen(ctx); err != nil {
		return nil, err
	}
	return ff, nil
}

func (ff *FeatureFlagSDK) refreshFlags(ctx context.Context) error {
	flags, err := ff.getAllFlags(ctx)
	if err != nil {
		return err
	}
	ff.storeFlags(flags)
	return nil
}

type FFResponse struct {
	Bool  bool
	Error error
}

func (fr FFResponse) WithDefault(ffDefault bool) bool {
	if fr.Error != nil {
		return ffDefault
	}

	return fr.Bool
}

func (fr FFResponse) Err() (bool, error) {
	return fr.Bool, fr.Error
}

func (fr FFResponse) Val() bool {
	return fr.Bool
}

func (ff *FeatureFlagSDK) GetFeatureFlag(key string, sessionID ...string) FFResponse {
	flags := ff.loadFlags()
	if flags == nil {
		return FFResponse{ff.ffDefault, ErrNotFoundFeatureFlag}
	}

	flag, ok := flags[key]
	if !ok {
		return FFResponse{ff.ffDefault, ErrNotFoundFeatureFlag}
	}

	if !flag.IsUseStrategy() {
		ff.recordRead(key, flag.Active)
		return FFResponse{flag.Active, nil}
	}

	sid := ""
	if len(sessionID) > 0 {
		sid = sessionID[0]
	}

	value := flag.ValidateStrategy(sid).Active
	ff.recordRead(key, value)
	return FFResponse{value, nil}
}

func (ff *FeatureFlagSDK) getAllFlags(ctx context.Context) (map[string]Flag, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/featureflag/%s/all", ff.host, ff.project), nil)
	if err != nil {
		return nil, fmt.Errorf("error on create request: %w", err)
	}
	if ff.token != "" {
		req.Header.Set("Authorization", ff.token)
	}

	resp, err := ff.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error on get features flags :%w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, &poll.StatusError{Code: resp.StatusCode, Path: req.URL.Path}
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error on io read all, %w", err)
	}

	var flags []Flag
	if err := json.Unmarshal(body, &flags); err != nil {
		return nil, fmt.Errorf("error on decode json: %w", err)
	}

	output := make(map[string]Flag)
	for _, flag := range flags {
		output[flag.FlagName] = flag
	}

	return output, nil
}
