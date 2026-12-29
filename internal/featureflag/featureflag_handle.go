package featureflag

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/caramelotech/flaguinho/internal/audit"
	"github.com/caramelotech/flaguinho/internal/ctxutils"
	"github.com/caramelotech/flaguinho/internal/errorutils"
	"github.com/caramelotech/flaguinho/internal/middlewares"
	"github.com/google/uuid"
)

// ProjectAccessChecker decide se o usuário identificado por email pode
// acessar project. Satisfeita por *user.Service (admin sempre pode; membro
// só nos projects liberados para ele).
type ProjectAccessChecker interface {
	HasProjectAccess(ctx context.Context, email, project string) (bool, error)
	// MustChangePassword reporta se email ainda não trocou a senha do
	// primeiro acesso — usado por requirePasswordChanged para bloquear as
	// rotas de feature flag até essa troca acontecer.
	MustChangePassword(ctx context.Context, email string) (bool, error)
}

type Handler struct {
	routes  map[string]func(w http.ResponseWriter, r *http.Request)
	service *Service
	checker ProjectAccessChecker
}

const featureFlagPrefix = "/featureflag/{project}"

func NewFeatureFlagHandler(service *Service, checker ProjectAccessChecker) *Handler {
	handler := new(Handler)
	handler.service = service
	handler.checker = checker
	handler.routes = map[string]func(w http.ResponseWriter, r *http.Request){
		"GET /featureflag/projects":                            middlewares.RequireServiceOrLogin(handler.requirePasswordChanged(handler.listProjects)),
		fmt.Sprintf("PATCH %s", featureFlagPrefix):             middlewares.RequireServiceOrLogin(handler.requirePasswordChanged(handler.requireProjectAccess(handler.createOrUpdate))),
		fmt.Sprintf("DELETE %s/{key}", featureFlagPrefix):      middlewares.RequireServiceOrLogin(handler.requirePasswordChanged(handler.requireProjectAccess(handler.delete))),
		fmt.Sprintf("GET %s/all", featureFlagPrefix):           middlewares.RequireReaderOrLogin(handler.requirePasswordChanged(handler.requireProjectAccess(handler.getAll))),
		fmt.Sprintf("GET %s/history/{key}", featureFlagPrefix): middlewares.RequireServiceOrLogin(handler.requirePasswordChanged(handler.requireProjectAccess(handler.history))),
		fmt.Sprintf("GET %s/{key}", featureFlagPrefix):         middlewares.RequireServiceOrLogin(handler.requirePasswordChanged(handler.requireProjectAccess(handler.get))),
		fmt.Sprintf("GET %s/sdk/{key}", featureFlagPrefix):     middlewares.Authorization(middlewares.CheckPermission(handler.getFeatureFlagBySDK, middlewares.USERNAME_SDK)),
	}

	return handler
}

func (h *Handler) GetRoutes() map[string]func(w http.ResponseWriter, r *http.Request) {
	return h.routes
}

// requireProjectAccess exige que o usuário identificado por RequireLogin (ou
// pelo token de serviço, via RequireServiceOrLogin) tenha permissão sobre o
// project da própria URL. Chamadas via SERVICE_CLIENT_AT (email sentinela
// middlewares.ServiceAccountEmail) continuam irrestritas, como já eram antes
// desta checagem existir — automação não é escopada por project.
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

func (h *Handler) requirePasswordChanged(inner http.HandlerFunc) http.HandlerFunc {
	return middlewares.RequirePasswordChanged(h.checker.MustChangePassword, inner)
}

func (h *Handler) createOrUpdate(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	ctx := r.Context()

	project := r.PathValue("project")

	var payload Dto
	if err := errorutils.DecodeJSON(r, &payload); err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	featureflag, err := ToDomain(project, payload)
	if err != nil {
		errorutils.WriteHTTP(w, r, errorutils.NewValidationError(err.Error()))
		return
	}

	keepStrategy := payload.Strategies == nil
	force := r.URL.Query().Get("force") == "true"
	saved, err := h.service.CreateOrUpdate(ctx, project, featureflag, keepStrategy, force)
	if err != nil {
		var conflict *VersionConflictError
		if errors.As(err, &conflict) {
			writeFlagJSON(w, http.StatusConflict, conflict.Current)
			return
		}
		errorutils.WriteHTTP(w, r, err)
		return
	}

	writeFlagJSON(w, http.StatusOK, saved)
}

func writeFlagJSON(w http.ResponseWriter, status int, entity Entity) {
	output, err := json.Marshal(entity)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(output)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	project := r.PathValue("project")
	if err := ValidateProject(project); err != nil {
		errorutils.WriteHTTP(w, r, errorutils.NewValidationError(err.Error()))
		return
	}

	key := r.PathValue("key")
	if key == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	flagID, version, err := deleteTarget(r)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	force := r.URL.Query().Get("force") == "true"
	if err := h.service.RemoveFeatureFlag(ctx, project, key, flagID, version, force); err != nil {
		var conflict *VersionConflictError
		if errors.As(err, &conflict) {
			writeFlagJSON(w, http.StatusConflict, conflict.Current)
			return
		}
		errorutils.WriteHTTP(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// deleteTarget lê do body o id e a version da flag que o cliente leu.
func deleteTarget(r *http.Request) (uuid.UUID, Version, error) {
	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return uuid.Nil, 0, err
		}
		return uuid.Nil, 0, errorutils.NewValidationError("error reading request body")
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return uuid.Nil, 0, nil
	}

	var payload struct {
		ID      uuid.UUID `json:"id"`
		Version int       `json:"version"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return uuid.Nil, 0, errorutils.NewValidationError("invalid JSON body")
	}
	return payload.ID, Version(payload.Version), nil
}

func (h *Handler) history(w http.ResponseWriter, r *http.Request) {
	project := r.PathValue("project")
	if err := ValidateProject(project); err != nil {
		errorutils.WriteHTTP(w, r, errorutils.NewValidationError(err.Error()))
		return
	}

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

	history, err := h.service.History(r.Context(), project, key, page, limit)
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

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	project := r.PathValue("project")
	if err := ValidateProject(project); err != nil {
		errorutils.WriteHTTP(w, r, errorutils.NewValidationError(err.Error()))
		return
	}

	key := r.PathValue("key")

	if key == "" {
		errorutils.WriteHTTP(w, r, errorutils.NewValidationError("required key params"))
		return
	}

	sessionID := r.Header.Get("session_id")
	ff, err := h.service.GetFeatureFlag(ctx, project, key, sessionID)

	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	output, err := json.Marshal(DtoFromDomain(ff))
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	errorutils.WriteJSON(w, http.StatusOK, output)
}

// SdkResponse é o contrato da rota de leitura do SDK, que devolve o
// status booleano e a versão da flag (`{"status": true, "version": 1}`).
type SdkResponse struct {
	Status  bool    `json:"status"`
	Version Version `json:"version"`
}

func (h *Handler) getFeatureFlagBySDK(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	project := r.PathValue("project")
	if err := ValidateProject(project); err != nil {
		errorutils.WriteHTTP(w, r, errorutils.NewValidationError(err.Error()))
		return
	}

	key := r.PathValue("key")

	if key == "" {
		errorutils.WriteHTTP(w, r, errorutils.NewValidationError("required key params"))
		return
	}

	sessionID := r.Header.Get("session_id")
	flag, err := h.service.GetFeatureFlagBySDK(ctx, project, key, sessionID)

	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	output, err := json.Marshal(SdkResponse{Status: flag.Active, Version: flag.Version})
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	errorutils.WriteJSON(w, http.StatusOK, output)
}

// filterAccessibleProjects reduz projects à sublista que emailValue pode
// acessar (contas de serviço veem tudo, sem filtro — mesmo critério de
// requireProjectAccess).
func (h *Handler) filterAccessibleProjects(ctx context.Context, emailValue string, projects []string) ([]string, error) {
	if emailValue == middlewares.ServiceAccountEmail {
		return projects, nil
	}

	filtered := make([]string, 0, len(projects))
	for _, project := range projects {
		ok, err := h.checker.HasProjectAccess(ctx, emailValue, project)
		if err != nil {
			return nil, err
		}
		if ok {
			filtered = append(filtered, project)
		}
	}
	return filtered, nil
}

func (h *Handler) listProjects(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	projects, err := h.service.ListProjects(ctx)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	emailValue, _ := ctxutils.GetValueCtx(ctx, ctxutils.EMAIL_KEY).(string)
	projects, err = h.filterAccessibleProjects(ctx, emailValue, projects)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	b, err := json.Marshal(projects)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	errorutils.WriteJSON(w, http.StatusOK, b)
}

func (h *Handler) getAll(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	project := r.PathValue("project")
	if err := ValidateProject(project); err != nil {
		errorutils.WriteHTTP(w, r, errorutils.NewValidationError(err.Error()))
		return
	}

	// TODO: Possibilitar receber um parametro de query para filtrar por status
	// status := r.URL.Query().Get("status")

	database, err := h.service.GetAllFeatureFlag(ctx, project)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	result := make([]Entity, 0, len(database))
	for _, entity := range database {
		result = append(result, entity)
	}

	b, err := json.Marshal(result)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	errorutils.WriteJSON(w, http.StatusOK, b)
}
