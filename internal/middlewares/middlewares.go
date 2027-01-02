package middlewares

import (
	"bufio"
	"context"
	"errors"
	"expvar"
	"fmt"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/caramelotech/flaguinho/internal/authutils"
	"github.com/caramelotech/flaguinho/internal/ctxlog"
	"github.com/caramelotech/flaguinho/internal/ctxutils"
	"github.com/caramelotech/flaguinho/internal/env"
	"github.com/caramelotech/flaguinho/internal/errorutils"
)

const (
	KEY              = "client"
	USERNAME_SERVICE = "SERVICE_CLIENT"
	USERNAME_SDK     = "SDK_CLIENT"

	// SessionCookieName é o cookie de sessão do login humano (distinto do
	// cookie legado "token" usado pelo fluxo SERVICE_CLIENT/SDK_CLIENT em
	// POST /auth), lido tanto aqui quanto por internal/auth ao emitir o JWT.
	SessionCookieName = "ff_session"

	// ServiceAccountEmail é o valor sentinela gravado em EMAIL_KEY quando a
	// requisição é autenticada via segredo de PROJECT_SDK_SECRETS, não por
	// login humano — usado por quem consome EMAIL_KEY para reconhecer esse
	// caso e tratá-lo como acesso de máquina nas rotas do SDK.
	ServiceAccountEmail = "service-account"
	loginRedirectPath   = "/auth/login"
)

var projectPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

func secretMatches(header, project string, secrets map[string]string) bool {
	if header == "" || project == "" || secrets == nil {
		return false
	}
	return secrets[project] == header
}

func anySecret(header string, secrets map[string]string) bool {
	if header == "" {
		return false
	}
	for _, secret := range secrets {
		if secret == header {
			return true
		}
	}
	return false
}

func sdkSecretMatches(r *http.Request) bool {
	header := r.Header.Get("Authorization")
	cfg := env.Get()
	if cfg == nil {
		return false
	}
	if project := r.PathValue("project"); project != "" {
		if !projectPattern.MatchString(project) {
			return anySecret(header, cfg.ProjectSDKSecrets)
		}
		return secretMatches(header, project, cfg.ProjectSDKSecrets)
	}
	return anySecret(header, cfg.ProjectSDKSecrets)
}

func CheckPermission(h http.HandlerFunc, permission string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := ctxutils.GetValueCtx(r.Context(), KEY)
		if key == permission {
			h.ServeHTTP(w, r)
			return
		}

		w.WriteHeader(http.StatusForbidden)
	}
}

func Authorization(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if !sdkSecretMatches(r) {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		request := r.WithContext(ctxutils.SetContext(r.Context(), KEY, USERNAME_SDK))
		h.ServeHTTP(w, request)
	}
}

func Authentication(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("token")
		if err != nil {
			if errors.Is(err, http.ErrNoCookie) {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		if err := authutils.VerifyToken(cookie.Value); err != nil {
			w.WriteHeader(http.StatusForbidden)
			return
		}

		h.ServeHTTP(w, r)
	}
}

// extractEmail lê o claim "email" de dentro do payload genérico devolvido por
// authutils.GetDataJWT — depois do round-trip por JSON, um map[string]string
// passado a CreateToken sempre volta como map[string]any.
func extractEmail(raw any) (string, bool) {
	data, ok := raw.(map[string]any)
	if !ok {
		return "", false
	}

	email, ok := data["email"].(string)
	return email, ok
}

// redirectOrUnauthorized responde 401 para chamadas de API (fetch/XHR) e 302
// para /auth/login em navegação de página (o browser pedindo text/html).
func redirectOrUnauthorized(w http.ResponseWriter, r *http.Request) {
	if strings.Contains(r.Header.Get("Accept"), "text/html") {
		http.Redirect(w, r, loginRedirectPath, http.StatusFound)
		return
	}

	w.WriteHeader(http.StatusUnauthorized)
}

// RequireLogin exige uma sessão de login humano válida (cookie ff_session
// contendo um JWT com claim "email") e propaga o email autenticado no
// contexto sob EMAIL_KEY.
func RequireLogin(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(SessionCookieName)
		if err != nil {
			redirectOrUnauthorized(w, r)
			return
		}

		if err := authutils.VerifyToken(cookie.Value); err != nil {
			redirectOrUnauthorized(w, r)
			return
		}

		raw, err := authutils.GetDataJWT(cookie.Value)
		if err != nil {
			redirectOrUnauthorized(w, r)
			return
		}

		email, ok := extractEmail(raw)
		if !ok {
			redirectOrUnauthorized(w, r)
			return
		}

		ctx := ctxutils.SetContext(r.Context(), ctxutils.EMAIL_KEY, email)
		h.ServeHTTP(w, r.WithContext(ctx))
	}
}

// RequireReaderOrLogin aceita o segredo de PROJECT_SDK_SECRETS do project
// ou uma sessão de login.
func RequireReaderOrLogin(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if sdkSecretMatches(r) {
			ctx := ctxutils.SetContext(r.Context(), ctxutils.EMAIL_KEY, ServiceAccountEmail)
			h.ServeHTTP(w, r.WithContext(ctx))
			return
		}

		RequireLogin(h).ServeHTTP(w, r)
	}
}

// RequireSDKOrLogin aceita o segredo de PROJECT_SDK_SECRETS do project, ou o login.
func RequireSDKOrLogin(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if sdkSecretMatches(r) {
			ctx := ctxutils.SetContext(r.Context(), ctxutils.EMAIL_KEY, ServiceAccountEmail)
			h.ServeHTTP(w, r.WithContext(ctx))
			return
		}
		RequireLogin(h).ServeHTTP(w, r)
	}
}

// RequireContentHubReader aceita qualquer segredo de PROJECT_SDK_SECRETS ou o login.
func RequireContentHubReader(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cfg := env.Get()
		if cfg != nil && anySecret(r.Header.Get("Authorization"), cfg.ProjectSDKSecrets) {
			ctx := ctxutils.SetContext(r.Context(), ctxutils.EMAIL_KEY, ServiceAccountEmail)
			h.ServeHTTP(w, r.WithContext(ctx))
			return
		}
		RequireLogin(h).ServeHTTP(w, r)
	}
}

type UserCheck func(ctx context.Context, email string) (bool, error)

// RequirePasswordChanged bloqueia quem ainda não trocou a senha do primeiro
// acesso. Contas de serviço, sem usuário humano por trás, ficam de fora.
func RequirePasswordChanged(mustChangePassword UserCheck, h http.HandlerFunc) http.HandlerFunc {
	return forbidUserWhen(mustChangePassword, true, "password change required", h)
}

// RequireAdmin exige o papel admin de usuários humanos. Contas de serviço
// ficam de fora.
func RequireAdmin(isAdmin UserCheck, h http.HandlerFunc) http.HandlerFunc {
	return forbidUserWhen(isAdmin, false, "admin role required", h)
}

func forbidUserWhen(check UserCheck, forbidden bool, message string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email, _ := ctxutils.GetValueCtx(r.Context(), ctxutils.EMAIL_KEY).(string)
		if email == ServiceAccountEmail {
			h.ServeHTTP(w, r)
			return
		}

		result, err := check(r.Context(), email)
		if err != nil {
			errorutils.WriteHTTP(w, r, err)
			return
		}
		if result == forbidden {
			w.WriteHeader(http.StatusForbidden)
			w.Write([]byte(message))
			return
		}

		h.ServeHTTP(w, r)
	}
}

// responseWriter é um wrapper para capturar o status code da response
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// Flush implementa http.Flusher
func (rw *responseWriter) Flush() {
	if flusher, ok := rw.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// Hijack implementa http.Hijacker
func (rw *responseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if hijacker, ok := rw.ResponseWriter.(http.Hijacker); ok {
		return hijacker.Hijack()
	}
	return nil, nil, errors.New("http.Hijacker not supported")
}

// Push implementa http.Pusher
func (rw *responseWriter) Push(target string, opts *http.PushOptions) error {
	if pusher, ok := rw.ResponseWriter.(http.Pusher); ok {
		return pusher.Push(target, opts)
	}
	return errors.New("http.Pusher not supported")
}

// noLogPrefixes lista os prefixos de rota cujas requisições não devem gerar
// o log "HTTP Request" — health check e o frontend do dashboard (assets
// estáticos, poll de navegação) geram ruído sem valor de observabilidade.
var noLogPrefixes = []string{"/ping", "/ready", "/metrics", "/dashboard"}

func shouldSkipLog(path string) bool {
	for _, prefix := range noLogPrefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

// Métricas expostas em GET /metrics, por rota e status.
var (
	requestsTotal     = expvar.NewMap("http_requests_total")
	requestDurationMs = expvar.NewMap("http_request_duration_ms_total")
)

// Logger adiciona o logger ao contexto, loga cada requisição e conta as métricas.
// Os bodies ficam fora do log: podem ser grandes e conter dados sensíveis.
func Logger(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logger := ctxlog.NewLogger(r.Context())
		if shouldSkipLog(r.URL.Path) {
			h.ServeHTTP(w, r.WithContext(ctxlog.SetLogger(r.Context(), logger)))
			return
		}

		start := time.Now()
		logger = logger.With(
			"method", r.Method,
			"path", r.URL.Path,
			"remote_addr", r.RemoteAddr,
			"user_agent", r.UserAgent(),
		)

		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		h.ServeHTTP(rw, r.WithContext(ctxlog.SetLogger(r.Context(), logger)))

		duration := time.Since(start)
		// r.Pattern é a rota registrada, não a URL: o número de chaves é limitado.
		key := fmt.Sprintf("%s %d", r.Pattern, rw.statusCode)
		requestsTotal.Add(key, 1)
		requestDurationMs.Add(key, duration.Milliseconds())

		logger.Info("HTTP Request",
			"status_code", rw.statusCode,
			"duration_ms", duration.Milliseconds(),
		)
	}
}
