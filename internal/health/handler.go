package health

import (
	"context"
	"expvar"
	"fmt"
	"net/http"
	"time"

	"github.com/caramelotech/flaguinho/internal/ctxlog"
	"github.com/caramelotech/flaguinho/internal/middlewares"
)

const readyTimeout = 2 * time.Second

type Handler struct {
	routes map[string]func(w http.ResponseWriter, r *http.Request)
	ready  func(ctx context.Context) error
}

// NewHandler recebe em ready a checagem das dependências (ex.: ping no MongoDB).
func NewHandler(ready func(ctx context.Context) error) *Handler {
	handler := new(Handler)
	handler.ready = ready
	handler.routes = map[string]func(w http.ResponseWriter, r *http.Request){
		"GET /ping":  handler.Ping,
		"GET /ready": handler.Ready,
		// shortcut: JSON do expvar; trocar pelo cliente Prometheus quando houver um coletor.
		"GET /metrics": middlewares.RequireServiceOrLogin(expvar.Handler().ServeHTTP),
	}

	return handler
}

func (h *Handler) GetRoutes() map[string]func(w http.ResponseWriter, r *http.Request) {
	return h.routes
}

// Ping é o liveness: só diz que o processo responde.
func (h *Handler) Ping(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "pong")
}

// Ready é o readiness: 503 enquanto o banco não responder.
func (h *Handler) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), readyTimeout)
	defer cancel()

	if err := h.ready(ctx); err != nil {
		ctxlog.GetLogger(ctx).Error("readiness check failed", "error", err)
		http.Error(w, "not ready", http.StatusServiceUnavailable)
		return
	}

	fmt.Fprintf(w, "ready")
}
