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

	sleeper time.Duration

	// mu protege db e os contadores do balanceador, que mudam a cada leitura.
	mu sync.Mutex
	db map[string]Content
}

func NewContenthubSDK(hostFF string) *ContenthubSDK {
	sdk := &ContenthubSDK{client: &http.Client{Timeout: poll.RequestTimeout}, host: hostFF, sleeper: time.Second * 60}
	return sdk
}

func (c *ContenthubSDK) storeContents(contents map[string]Content) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.db = contents
}

func (c *ContenthubSDK) WithEventualConsistency(time time.Duration) *ContenthubSDK {
	c.sleeper = time
	return c
}

// WithToken define o token (SDK_CLIENT_AT do servidor) enviado no header
// Authorization ao buscar os conteúdos.
func (c *ContenthubSDK) WithToken(token string) *ContenthubSDK {
	c.token = token
	return c
}

// Listenner carrega os conteúdos na inicialização e mantém o cache em memória
// atualizado via polling periódico (WithEventualConsistency define o intervalo).
// A chamada bloqueia até o contexto ser cancelado, então normalmente é executada
// em uma goroutine. Se o servidor estiver fora do ar na inicialização, a carga é
// repetida com backoff; erros do cliente (ex.: token inválido) retornam imediatamente.
//
// O cache tem consistência eventual: para o valor mais recente, consulte
// GET /contenthub/sdk/{key} no servidor.
func (c *ContenthubSDK) Listenner(ctx context.Context) (*ContenthubSDK, error) {
	err := poll.Retry(ctx, func() error {
		contents, err := c.getAllContents(ctx)
		if err == nil {
			c.storeContents(contents)
		}
		return err
	})
	if err != nil {
		return nil, err
	}

	// Polling bloqueante até o contexto ser cancelado.
	c.refresh(ctx)

	return c, nil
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
	c.mu.Lock()
	defer c.mu.Unlock()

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

func (c *ContenthubSDK) refresh(ctx context.Context) {
	ticker := time.NewTicker(c.sleeper)
	defer ticker.Stop()

	fmt.Printf("🔄 Refresh iniciado - atualizando contents a cada %v\n", c.sleeper)

	for {
		select {
		case <-ctx.Done():
			fmt.Println("🛑 Refresh encerrado")
			return
		case <-ticker.C:
			contents, err := c.getAllContents(ctx)
			if err != nil {
				fmt.Printf("error on refresh contents: %v\n", err)
				continue
			}

			c.storeContents(contents)
			fmt.Println("✅ Contents atualizados via refresh")
		}
	}
}
