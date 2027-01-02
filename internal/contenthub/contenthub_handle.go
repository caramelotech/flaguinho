package contenthub

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/caramelotech/flaguinho/internal/ctxutils"
	"github.com/caramelotech/flaguinho/internal/errorutils"
	"github.com/caramelotech/flaguinho/internal/middlewares"
)

type ContenthubHandler struct {
	routes  map[string]func(w http.ResponseWriter, r *http.Request)
	service *Service
	checker UserChecker
}

type UserChecker interface {
	IsAdmin(ctx context.Context, email string) (bool, error)
	MustChangePassword(ctx context.Context, email string) (bool, error)
}

const contenthubRouterPrefix = "/contenthub"

func NewContenthubHandler(service *Service, checker UserChecker) *ContenthubHandler {
	handler := new(ContenthubHandler)
	handler.service = service
	handler.checker = checker
	handler.routes = map[string]func(w http.ResponseWriter, r *http.Request){
		fmt.Sprintf("PATCH %s", contenthubRouterPrefix):         middlewares.RequireLogin(handler.requirePasswordChanged(handler.requireOwner(handler.patchContenthub))),
		fmt.Sprintf("DELETE %s/{key}", contenthubRouterPrefix):  middlewares.RequireLogin(handler.requirePasswordChanged(handler.requireOwner(handler.deleteContenthub))),
		fmt.Sprintf("GET %ss", contenthubRouterPrefix):          middlewares.RequireContentHubReader(handler.requirePasswordChanged(handler.getAllContenthub)),
		fmt.Sprintf("GET %s/{key}", contenthubRouterPrefix):     middlewares.RequireLogin(handler.requirePasswordChanged(handler.getContentHub)),
		fmt.Sprintf("GET %s/sdk/{key}", contenthubRouterPrefix): middlewares.RequireContentHubReader(handler.requirePasswordChanged(handler.getContentHubBySDK)),
	}

	return handler
}

func (h ContenthubHandler) GetRoutes() map[string]func(w http.ResponseWriter, r *http.Request) {
	return h.routes
}

func (h ContenthubHandler) requireOwner(inner http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email, _ := ctxutils.GetValueCtx(r.Context(), ctxutils.EMAIL_KEY).(string)
		owner, err := h.checker.IsAdmin(r.Context(), email)
		if err != nil {
			errorutils.WriteHTTP(w, r, err)
			return
		}
		if !owner {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte("no permission for this action"))
			return
		}
		inner(w, r)
	}
}

func (h ContenthubHandler) requirePasswordChanged(inner http.HandlerFunc) http.HandlerFunc {
	return middlewares.RequirePasswordChanged(h.checker.MustChangePassword, inner)
}

// contentKey lê a chave do path. O ?key= tem prioridade porque era a única forma
// aceita antes, com um segmento qualquer no path.
func contentKey(r *http.Request) string {
	if key := r.URL.Query().Get("key"); key != "" {
		return key
	}
	return r.PathValue("key")
}

func (h ContenthubHandler) patchContenthub(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	defer r.Body.Close()

	var payload Dto
	if err := errorutils.DecodeJSON(r, &payload); err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	payloadEntity, err := payload.ToDomain()
	if err != nil {
		errorutils.WriteHTTP(w, r, errorutils.NewValidationError(err.Error()))
		return
	}

	if err := h.service.CreateOrUpdate(ctx, payloadEntity); err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h ContenthubHandler) getContentHub(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	key := contentKey(r)
	if key == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	content, err := h.service.GetContentHub(ctx, key)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	b, err := json.Marshal(FromDomain(content))
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	errorutils.WriteJSON(w, http.StatusOK, b)
}

func (h ContenthubHandler) getAllContenthub(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	contents, err := h.service.GetAllContentHub(ctx)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	result := make([]Entity, 0, len(contents))
	for _, entity := range contents {
		result = append(result, entity)
	}

	b, err := json.Marshal(result)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	errorutils.WriteJSON(w, http.StatusOK, b)
}

func (h ContenthubHandler) deleteContenthub(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	key := contentKey(r)
	if key == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := h.service.RemoveContentHub(ctx, key); err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	w.WriteHeader(http.StatusOK)

}

func (h ContenthubHandler) getContentHubBySDK(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	key := r.PathValue("key")
	if key == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	content, err := h.service.GetContentHub(ctx, key)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	b, err := json.Marshal(FromDomain(content))
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	errorutils.WriteJSON(w, http.StatusOK, b)
}
