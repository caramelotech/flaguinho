package user

import (
	"encoding/json"
	"net/http"

	"github.com/caramelotech/flaguinho/internal/ctxutils"
	"github.com/caramelotech/flaguinho/internal/errorutils"
	"github.com/caramelotech/flaguinho/internal/middlewares"
)

const noPermission = "no permission for this action"

type Handler struct {
	routes  map[string]func(w http.ResponseWriter, r *http.Request)
	service *Service
}

func NewUserHandler(service *Service) *Handler {
	handler := new(Handler)
	handler.service = service
	handler.routes = map[string]func(w http.ResponseWriter, r *http.Request){
		"POST /users":           middlewares.RequireLogin(handler.requirePasswordChanged(handler.create)),
		"DELETE /users/{email}": middlewares.RequireLogin(handler.requirePasswordChanged(handler.delete)),
		"GET /users":            middlewares.RequireLogin(handler.requirePasswordChanged(handler.list)),
		"PATCH /users/{email}":  middlewares.RequireLogin(handler.requirePasswordChanged(handler.updateAccess)),
		"POST /users/{email}/require-password-change": middlewares.RequireLogin(handler.requirePasswordChanged(handler.requirePasswordChangeForUser)),
		"GET /me":            middlewares.RequireLogin(handler.me),
		"PATCH /me/password": middlewares.RequireLogin(handler.changePassword),
	}

	return handler
}

func (h *Handler) GetRoutes() map[string]func(w http.ResponseWriter, r *http.Request) {
	return h.routes
}

func (h *Handler) requirePasswordChanged(inner http.HandlerFunc) http.HandlerFunc {
	return middlewares.RequirePasswordChanged(h.service.MustChangePassword, inner)
}

type ChangePasswordDto struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (h *Handler) changePassword(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	ctx := r.Context()
	emailValue, _ := ctxutils.GetValueCtx(ctx, ctxutils.EMAIL_KEY).(string)

	var payload ChangePasswordDto
	if err := errorutils.DecodeJSON(r, &payload); err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	if err := h.service.ChangePassword(ctx, emailValue, payload.CurrentPassword, payload.NewPassword); err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) caller(r *http.Request) (Entity, error) {
	email, _ := ctxutils.GetValueCtx(r.Context(), ctxutils.EMAIL_KEY).(string)
	return h.service.GetByEmail(r.Context(), email)
}

func forbid(w http.ResponseWriter) {
	w.WriteHeader(http.StatusForbidden)
	_, _ = w.Write([]byte(noPermission))
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	ctx := r.Context()

	var payload CreateUserDto
	if err := errorutils.DecodeJSON(r, &payload); err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	if payload.Email == "" || payload.Password == "" {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("email and password are required"))
		return
	}

	caller, err := h.caller(r)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}
	if !caller.ManagesUsers() {
		forbid(w)
		return
	}
	if !caller.Owner && !adminMayAssign(caller, payload.Owner, payload.Grants) {
		forbid(w)
		return
	}
	if err := ValidateGrants(payload.Owner, payload.Grants); err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	if err := h.service.Register(ctx, payload.Email, payload.Password, payload.Owner, payload.Grants); err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func adminMayAssign(caller Entity, owner bool, grants []Grant) bool {
	if owner || len(grants) == 0 {
		return false
	}
	for _, grant := range grants {
		if grant.Role != GrantViewer && grant.Role != GrantWriter {
			return false
		}
		if !caller.IsProjectAdmin(grant.Project) {
			return false
		}
	}
	return true
}

func (h *Handler) updateAccess(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	ctx := r.Context()

	emailInput := r.PathValue("email")
	if emailInput == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var payload UpdateAccessDto
	if err := errorutils.DecodeJSON(r, &payload); err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	caller, err := h.caller(r)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}
	if !caller.ManagesUsers() {
		forbid(w)
		return
	}

	target, err := h.service.GetByEmail(ctx, emailInput)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	nextOwner := payload.Owner
	nextGrants := payload.Grants
	if !caller.Owner {
		if payload.Owner || target.Owner {
			forbid(w)
			return
		}
		merged, ok := mergeAdminGrants(caller, target.Grants, payload.Grants)
		if !ok {
			forbid(w)
			return
		}
		nextOwner = false
		nextGrants = merged
	}

	if err := ValidateGrants(nextOwner, nextGrants); err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	users, err := h.service.List(ctx)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}
	if target.Owner && !nextOwner && ownerCount(users) <= 1 {
		errorutils.WriteHTTP(w, r, errorutils.NewConflictError("cannot remove the last remaining owner"))
		return
	}

	if err := h.service.UpdateAccess(ctx, emailInput, nextOwner, nextGrants); err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// mergeAdminGrants deixa o admin alterar só os grants dos projects em que é admin.
// Grant de outro project permanece. Pedido que mexe em project alheio é recusado.
func mergeAdminGrants(caller Entity, current, requested []Grant) ([]Grant, bool) {
	requestedByProject := map[string]Grant{}
	for _, grant := range requested {
		if grant.Role != GrantViewer && grant.Role != GrantWriter {
			return nil, false
		}
		if !caller.IsProjectAdmin(grant.Project) {
			// Pode repetir um grant que já existia fora do alcance do admin.
			if existingRole(current, grant.Project) != grant.Role {
				return nil, false
			}
		}
		requestedByProject[grant.Project] = grant
	}

	merged := make([]Grant, 0, len(current)+len(requested))
	seen := map[string]bool{}
	for _, grant := range current {
		if caller.IsProjectAdmin(grant.Project) {
			if next, ok := requestedByProject[grant.Project]; ok {
				merged = append(merged, next)
				seen[grant.Project] = true
			}
			continue
		}
		merged = append(merged, grant)
		seen[grant.Project] = true
	}
	for _, grant := range requested {
		if seen[grant.Project] {
			continue
		}
		if !caller.IsProjectAdmin(grant.Project) {
			return nil, false
		}
		merged = append(merged, grant)
	}
	return merged, true
}

func existingRole(grants []Grant, project string) string {
	for _, grant := range grants {
		if grant.Project == project {
			return grant.Role
		}
	}
	return ""
}

func (h *Handler) requirePasswordChangeForUser(w http.ResponseWriter, r *http.Request) {
	caller, err := h.caller(r)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}
	if !caller.Owner {
		forbid(w)
		return
	}

	emailInput := r.PathValue("email")
	if emailInput == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := h.service.RequirePasswordChange(r.Context(), emailInput); err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	caller, err := h.caller(r)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}
	if !caller.Owner {
		forbid(w)
		return
	}

	emailInput := r.PathValue("email")
	if emailInput == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	users, err := h.service.List(ctx)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	target, err := h.service.GetByEmail(ctx, emailInput)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}
	if target.Owner && ownerCount(users) <= 1 {
		errorutils.WriteHTTP(w, r, errorutils.NewConflictError("cannot remove the last remaining owner"))
		return
	}

	if err := h.service.Remove(ctx, emailInput); err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func ownerCount(users []Entity) int {
	count := 0
	for _, item := range users {
		if item.Owner {
			count++
		}
	}
	return count
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	caller, err := h.caller(r)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}
	if !caller.ManagesUsers() {
		forbid(w)
		return
	}

	users, err := h.service.List(ctx)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}
	if !caller.Owner {
		users = filterUsersForAdmin(caller, users)
	}

	b, err := json.Marshal(users)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	errorutils.WriteJSON(w, http.StatusOK, b)
}

func filterUsersForAdmin(caller Entity, users []Entity) []Entity {
	filtered := make([]Entity, 0)
	for _, item := range users {
		if item.Owner {
			continue
		}
		for _, grant := range item.Grants {
			if caller.IsProjectAdmin(grant.Project) {
				filtered = append(filtered, item)
				break
			}
		}
	}
	return filtered
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	emailValue, _ := ctxutils.GetValueCtx(ctx, ctxutils.EMAIL_KEY).(string)

	u, err := h.service.GetByEmail(ctx, emailValue)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}
	if u.Grants == nil {
		u.Grants = []Grant{}
	}

	b, err := json.Marshal(u)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	errorutils.WriteJSON(w, http.StatusOK, b)
}
