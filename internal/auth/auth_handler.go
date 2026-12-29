package auth

import (
	"net/http"
	"strconv"
	"time"

	"github.com/caramelotech/flaguinho/internal/authutils"
	"github.com/caramelotech/flaguinho/internal/ctxutils"
	"github.com/caramelotech/flaguinho/internal/errorutils"
	"github.com/caramelotech/flaguinho/internal/middlewares"
	"github.com/caramelotech/flaguinho/internal/user"
)

// loginPagePath é a página de login do painel, servida por internal/dashboard.
const loginPagePath = "/dashboard/login"

type AuthHandler struct {
	routes      map[string]func(w http.ResponseWriter, r *http.Request)
	userService *user.Service
	limiter     *loginLimiter
}

func NewAuthHandler(userService *user.Service) *AuthHandler {
	handler := new(AuthHandler)
	handler.userService = userService
	handler.limiter = newLoginLimiter()
	handler.routes = map[string]func(w http.ResponseWriter, r *http.Request){
		"POST /auth":          middlewares.Authorization(handler.auth),
		"GET /auth/login":     redirectToLoginPage,
		"GET /auth/login/{$}": redirectToLoginPage,
		"POST /auth/login":    handler.login,
		"POST /auth/logout":   middlewares.RequireLogin(handler.logout),
	}

	return handler
}

func (h *AuthHandler) GetRoutes() map[string]func(w http.ResponseWriter, r *http.Request) {
	return h.routes
}

// redirectToLoginPage usa 302 para o navegador não guardar o destino.
func redirectToLoginPage(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, loginPagePath, http.StatusFound)
}

// auth mantém o fluxo legado (SERVICE_CLIENT/SDK_CLIENT -> cookie "token"),
// usado por automação, não pelo login humano descrito abaixo.
func (h *AuthHandler) auth(w http.ResponseWriter, r *http.Request) {
	username := ctxutils.GetValueCtx(r.Context(), middlewares.KEY)
	token, err := authutils.CreateToken(username)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:    "token",
		Value:   token,
		Expires: time.Now().Add(24 * time.Hour),
	})
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) login(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	ctx := r.Context()

	var payload loginRequest
	if err := errorutils.DecodeJSON(r, &payload); err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	key := loginKey(r, payload.Email)
	if !h.limiter.allow(key) {
		w.Header().Set("Retry-After", strconv.Itoa(int(loginWindow.Seconds())))
		http.Error(w, "too many login attempts, try again later", http.StatusTooManyRequests)
		return
	}

	if !h.userService.Authenticate(ctx, payload.Email, payload.Password) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte("invalid email or password"))
		return
	}
	h.limiter.reset(key)

	token, err := authutils.CreateToken(map[string]string{"email": payload.Email})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     middlewares.SessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})

	w.WriteHeader(http.StatusNoContent)
}

func (h *AuthHandler) logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     middlewares.SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})

	w.WriteHeader(http.StatusNoContent)
}
