package contenthub

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/caramelotech/flaguinho/sdk/internal/poll"
)

type ContenthubSDK struct {
	host      string
	token     string
	client    *http.Client
	ffDefault Value

	refreshInterval time.Duration

	dbAndBalancerCounters sync.Mutex
	db                    map[string]Content
}

func NewContenthubSDK(hostFF string) *ContenthubSDK {
	return &ContenthubSDK{
		client:          &http.Client{Timeout: poll.RequestTimeout},
		host:            hostFF,
		refreshInterval: poll.DefaultInterval,
	}
}

func (c *ContenthubSDK) storeContents(contents map[string]Content) {
	c.dbAndBalancerCounters.Lock()
	defer c.dbAndBalancerCounters.Unlock()
	c.db = contents
}

func (c *ContenthubSDK) WithEventualConsistency(interval time.Duration) *ContenthubSDK {
	c.refreshInterval = interval
	return c
}

func (c *ContenthubSDK) WithToken(sdkClientToken string) *ContenthubSDK {
	c.token = sdkClientToken
	return c
}

// Listen keeps the contents in memory up to date and blocks until ctx is cancelled.
func (c *ContenthubSDK) Listen(ctx context.Context) error {
	if err := poll.Retry(ctx, func() error { return c.refreshContents(ctx) }); err != nil {
		return err
	}

	poll.Every(ctx, c.refreshInterval, func() error { return c.refreshContents(ctx) })
	return nil
}

// Deprecated: use Listen.
func (c *ContenthubSDK) Listenner(ctx context.Context) (*ContenthubSDK, error) {
	if err := c.Listen(ctx); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *ContenthubSDK) refreshContents(ctx context.Context) error {
	contents, err := c.getAllContents(ctx)
	if err != nil {
		return err
	}
	c.storeContents(contents)
	return nil
}

type Result struct {
	value Value
	error error
}

func (fr Result) Err() (Value, error) {
	return fr.value, fr.error
}

func (fr Result) Val() Value {
	return fr.value
}

func (fr Result) String() string {
	return string(fr.value)
}

func (fr Result) DecodeJson(value any) error {
	return json.Unmarshal(fr.value, value)
}

func (c *ContenthubSDK) Content(key string, sessionID ...string) Result {
	c.dbAndBalancerCounters.Lock()
	defer c.dbAndBalancerCounters.Unlock()

	content, ok := c.db[key]

	if !ok {
		return Result{c.ffDefault, ErrNotFoundContenthub}
	}

	if len(sessionID) == 0 {
		return Result{content.Value(), nil}
	}

	ch := content.SessionStrategy.Val(sessionID[0])
	b, _ := json.Marshal(ch)

	return Result{b, nil}

}

func (c *ContenthubSDK) getAllContents(ctx context.Context) (map[string]Content, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/contenthubs", c.host), nil)
	if err != nil {
		return nil, fmt.Errorf("error on create request: %w", err)
	}
	if c.token != "" {
		req.Header.Set("Authorization", c.token)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error on get features Contents :%w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, &poll.StatusError{Code: resp.StatusCode, Path: req.URL.Path}
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error on io read all, %w", err)
	}

	var contents []Content
	if err := json.Unmarshal(body, &contents); err != nil {
		return nil, fmt.Errorf("error on json unmarshal, %w", err)
	}

	output := make(map[string]Content)
	for _, content := range contents {
		output[content.Key] = content
	}

	return output, nil
}
