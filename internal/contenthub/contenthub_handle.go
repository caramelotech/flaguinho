package contenthub

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/caramelotech/flaguinho/internal/errorutils"
	"github.com/caramelotech/flaguinho/internal/middlewares"
)

type ContenthubHandler struct {
	routes  map[string]func(w http.ResponseWriter, r *http.Request)
	service *Service
}

const contenthubRouterPrefix = "/contenthub"

func NewContenthubHandler(service *Service) *ContenthubHandler {
	handler := new(ContenthubHandler)
	handler.service = service
	handler.routes = map[string]func(w http.ResponseWriter, r *http.Request){
		fmt.Sprintf("PATCH %s", contenthubRouterPrefix):         middlewares.RequireServiceOrLogin(handler.patchContenthub),
		fmt.Sprintf("DELETE %s/{key}", contenthubRouterPrefix):  middlewares.RequireServiceOrLogin(handler.deleteContenthub),
		fmt.Sprintf("GET %ss", contenthubRouterPrefix):          middlewares.RequireReaderOrLogin(handler.getAllContenthub),
		fmt.Sprintf("GET %s/{key}", contenthubRouterPrefix):     middlewares.RequireServiceOrLogin(handler.getContentHub),
		fmt.Sprintf("GET %s/sdk/{key}", contenthubRouterPrefix): middlewares.RequireReaderOrLogin(handler.getContentHubBySDK),
	}

	return handler
}

func (h ContenthubHandler) GetRoutes() map[string]func(w http.ResponseWriter, r *http.Request) {
	return h.routes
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

	payload := FromDomain(content)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}
}

func (h ContenthubHandler) getAllContenthub(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	contents, err := h.service.GetAllContentHub(ctx)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	var result []Entity
	for _, entity := range contents {
		result = append(result, entity)
	}

	if err := json.NewEncoder(w).Encode(result); err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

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

	payload := FromDomain(content)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}
}
