package flagmetrics

import (
	"context"
	"net/http"

	"github.com/caramelotech/flaguinho/internal/ctxutils"
	"github.com/caramelotech/flaguinho/internal/errorutils"
	"github.com/caramelotech/flaguinho/internal/middlewares"
)

// ProjectAccessChecker decide se o usuário identificado por email pode
// acessar project. Satisfeita por *user.Service.
type ProjectAccessChecker interface {
	HasProjectAccess(ctx context.Context, email, project string) (bool, error)
	MustChangePassword(ctx context.Context, email string) (bool, error)
}

// Handler expõe o status e a ingestão de métricas de leitura.
// store nulo significa métricas desligadas.
type Handler struct {
	routes  map[string]func(w http.ResponseWriter, r *http.Request)
	store   Store
	checker ProjectAccessChecker
}

func NewHandler(store Store, checker ProjectAccessChecker) *Handler {
	handler := &Handler{
		store:   store,
		checker: checker,
	}
	handler.routes = map[string]func(w http.ResponseWriter, r *http.Request){
		"GET /featureflag/{project}/metrics/status": handler.reader(handler.status),
		"POST /featureflag/{project}/metrics":       handler.reader(handler.ingest),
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
