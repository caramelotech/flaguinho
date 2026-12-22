package featureflag

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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

	sleeper       time.Duration
	inMemoryFlags atomic.Pointer[map[string]Flag]
}

func NewFeatureFlagSDK(hostFF string, project string) *FeatureFlagSDK {
	sdk := &FeatureFlagSDK{client: &http.Client{Timeout: poll.RequestTimeout}, host: hostFF, project: project, sleeper: time.Second * 60}
	return sdk
}

func (c *FeatureFlagSDK) WithEventualConsistency(time time.Duration) *FeatureFlagSDK {
	c.sleeper = time
	return c
}

// WithToken define o token (SDK_CLIENT_AT do servidor) enviado no header
// Authorization ao buscar as flags.
func (c *FeatureFlagSDK) WithToken(token string) *FeatureFlagSDK {
	c.token = token
	return c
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

// Listenner carrega as flags do project na inicialização e mantém o cache em
// memória atualizado via polling periódico (WithEventualConsistency define o
// intervalo). A chamada bloqueia até o contexto ser cancelado, então normalmente
// é executada em uma goroutine. Se o servidor estiver fora do ar na inicialização,
// a carga é repetida com backoff; até lá, GetFeatureFlag responde com o default.
// Erros do cliente (ex.: token inválido) retornam imediatamente.
func (ff *FeatureFlagSDK) Listenner(ctx context.Context) (*FeatureFlagSDK, error) {
	err := poll.Retry(ctx, func() error {
		flags, err := ff.getAllFlags(ctx)
		if err == nil {
			ff.storeFlags(flags)
		}
		return err
	})
	if err != nil {
		return nil, err
	}

	// Polling bloqueante até o contexto ser cancelado.
	ff.refresh(ctx)

	return ff, nil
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
		return FFResponse{flag.Active, nil}
	}

	sid := ""
	if len(sessionID) > 0 {
		sid = sessionID[0]
	}

	// Evaluation is pure (sticky hash / session whitelist) — never mutates the shared map.
	evaluated := flag.ValidateStrategy(sid)
	return FFResponse{evaluated.Active, nil}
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

func (ff *FeatureFlagSDK) refresh(ctx context.Context) {
	ticker := time.NewTicker(ff.sleeper)
	defer ticker.Stop()

	fmt.Printf("🔄 Refresh started - updating flags every %v\n", ff.sleeper)

	for {
		select {
		case <-ctx.Done():
			fmt.Println("🛑 Refresh stopped")
			return
		case <-ticker.C:
			serverFlags, err := ff.getAllFlags(ctx)
			if err != nil {
				fmt.Printf("error on refresh flags: %v\n", err)
				continue
			}

			// Troca o mapa inteiro, para que flags apagadas no servidor também saiam do cache.
			ff.storeFlags(serverFlags)
		}
	}
}
