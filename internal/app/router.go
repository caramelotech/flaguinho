package app

import (
	"context"
	"net/http"

	"github.com/caramelotech/flaguinho/internal/auth"
	"github.com/caramelotech/flaguinho/internal/contenthub"
	"github.com/caramelotech/flaguinho/internal/dashboard"
	"github.com/caramelotech/flaguinho/internal/featureflag"
	"github.com/caramelotech/flaguinho/internal/flagmetrics"
	"github.com/caramelotech/flaguinho/internal/health"
	"github.com/caramelotech/flaguinho/internal/middlewares"
	"github.com/caramelotech/flaguinho/internal/user"
)

const maxBodyBytes = 1 << 20

type routeProvider interface {
	GetRoutes() map[string]func(w http.ResponseWriter, r *http.Request)
}

func NewRouter(services ServiceContainer, ready func(ctx context.Context) error) http.Handler {
	providers := []routeProvider{
		health.NewHandler(ready),
		auth.NewAuthHandler(services.UserService),
		user.NewUserHandler(services.UserService),
		featureflag.NewFeatureFlagHandler(services.FeatureFlagService, services.UserService),
		flagmetrics.NewHandler(services.MetricsStore, services.FeatureFlagRepository, services.UserService),
		contenthub.NewContenthubHandler(services.ContentHubService, services.UserService),
		dashboard.NewDashboardHandler(),
	}

	routes := http.NewServeMux()
	for _, provider := range providers {
		for pattern, handler := range provider.GetRoutes() {
			routes.HandleFunc(pattern, middlewares.Logger(handler))
		}
	}

	versioned := http.NewServeMux()
	versioned.Handle("/", routes)
	versioned.Handle("/v1/", http.StripPrefix("/v1", routes))

	return http.MaxBytesHandler(versioned, maxBodyBytes)
}
