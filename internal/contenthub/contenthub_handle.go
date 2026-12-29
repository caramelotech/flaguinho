package contenthub

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/caramelotech/flaguinho/internal/audit"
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
		fmt.Sprintf("PATCH %s", contenthubRouterPrefix):             middlewares.RequireServiceOrLogin(handler.requirePasswordChanged(handler.requireAdmin(handler.patchContenthub))),
		fmt.Sprintf("DELETE %s/{key}", contenthubRouterPrefix):      middlewares.RequireServiceOrLogin(handler.requirePasswordChanged(handler.requireAdmin(handler.deleteContenthub))),
		fmt.Sprintf("GET %ss", contenthubRouterPrefix):              middlewares.RequireReaderOrLogin(handler.requirePasswordChanged(handler.getAllContenthub)),
		fmt.Sprintf("GET %s/history/{key}", contenthubRouterPrefix): middlewares.RequireServiceOrLogin(handler.requirePasswordChanged(handler.history)),
		fmt.Sprintf("GET %s/{key}", contenthubRouterPrefix):         middlewares.RequireServiceOrLogin(handler.requirePasswordChanged(handler.getContentHub)),
		fmt.Sprintf("GET %s/sdk/{key}", contenthubRouterPrefix):     middlewares.RequireReaderOrLogin(handler.requirePasswordChanged(handler.getContentHubBySDK)),
	}

	return handler
}

func (h ContenthubHandler) GetRoutes() map[string]func(w http.ResponseWriter, r *http.Request) {
	return h.routes
}

func (h ContenthubHandler) requireAdmin(inner http.HandlerFunc) http.HandlerFunc {
	return middlewares.RequireAdmin(h.checker.IsAdmin, inner)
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

func (h ContenthubHandler) history(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if key == "" {
		errorutils.WriteHTTP(w, r, errorutils.NewValidationError("required key params"))
		return
	}

	page, limit, err := audit.ParseHistoryQuery(r.URL.Query())
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	history, err := h.service.History(r.Context(), key, page, limit)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	output, err := json.Marshal(history)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	errorutils.WriteJSON(w, http.StatusOK, output)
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
