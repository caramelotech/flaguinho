package flagmetrics

import (
	"context"
	"net/http"

	"github.com/caramelotech/flaguinho/internal/ctxutils"
	"github.com/caramelotech/flaguinho/internal/errorutils"
	"github.com/caramelotech/flaguinho/internal/featureflag"
	"github.com/caramelotech/flaguinho/internal/middlewares"
)

// ProjectAccessChecker decide se o usuário identificado por email pode
// acessar project. Satisfeita por *user.Service.
type ProjectAccessChecker interface {
	HasProjectAccess(ctx context.Context, email, project string) (bool, error)
	MustChangePassword(ctx context.Context, email string) (bool, error)
}

// Handler expõe as rotas de métricas de leitura. store nulo significa
// métricas desligadas. flags entra só para GetFF no histograma.
type Handler struct {
	routes  map[string]func(w http.ResponseWriter, r *http.Request)
	store   Store
	flags   featureflag.Adapter
	checker ProjectAccessChecker
}

func NewHandler(store Store, flags featureflag.Adapter, checker ProjectAccessChecker) *Handler {
	handler := &Handler{
		store:   store,
		flags:   flags,
		checker: checker,
	}
	handler.routes = map[string]func(w http.ResponseWriter, r *http.Request){
		"GET /featureflag/{project}/metrics/status": handler.reader(handler.status),
		"POST /featureflag/{project}/metrics":       handler.reader(handler.ingest),
		"GET /featureflag/{project}/metrics/{flag}": handler.service(handler.histogram),
	}
	return handler
}

func (h *Handler) GetRoutes() map[string]func(w http.ResponseWriter, r *http.Request) {
	return h.routes
}

// reader aplica RequireReaderOrLogin, RequirePasswordChanged e o acesso ao
// project, no mesmo critério das rotas de leitura de flag.
func (h *Handler) reader(inner http.HandlerFunc) http.HandlerFunc {
	return middlewares.RequireReaderOrLogin(h.requirePasswordChanged(h.requireProjectAccess(inner)))
}

// service é RequireServiceOrLogin + RequirePasswordChanged + acesso ao project.
// O token do SDK não passa: RequireServiceOrLogin só aceita SERVICE_CLIENT_AT
// ou sessão de login.
func (h *Handler) service(inner http.HandlerFunc) http.HandlerFunc {
	return middlewares.RequireServiceOrLogin(h.requirePasswordChanged(h.requireProjectAccess(inner)))
}

func (h *Handler) requirePasswordChanged(inner http.HandlerFunc) http.HandlerFunc {
	return middlewares.RequirePasswordChanged(h.checker.MustChangePassword, inner)
}

func (h *Handler) requireProjectAccess(inner http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		emailValue, _ := ctxutils.GetValueCtx(r.Context(), ctxutils.EMAIL_KEY).(string)
		if emailValue == middlewares.ServiceAccountEmail {
			inner(w, r)
			return
		}

		project := r.PathValue("project")
		ok, err := h.checker.HasProjectAccess(r.Context(), emailValue, project)
		if err != nil {
			errorutils.WriteHTTP(w, r, err)
			return
		}
		if !ok {
			w.WriteHeader(http.StatusForbidden)
			w.Write([]byte("no access to this project"))
			return
		}

		inner(w, r)
	}
}

func writeMetricsDisabled(w http.ResponseWriter) {
	http.Error(w, "metrics_disabled", http.StatusNotFound)
}
