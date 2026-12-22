package app

import (
	"context"
	"net/http"

	"github.com/caramelotech/flaguinho/internal/auth"
	"github.com/caramelotech/flaguinho/internal/contenthub"
	"github.com/caramelotech/flaguinho/internal/dashboard"
	"github.com/caramelotech/flaguinho/internal/featureflag"
	"github.com/caramelotech/flaguinho/internal/health"
	"github.com/caramelotech/flaguinho/internal/user"
)

func NewHandlers(services ServiceContainer, ready func(ctx context.Context) error) map[string]func(w http.ResponseWriter, r *http.Request) {
	output := make(map[string]func(w http.ResponseWriter, r *http.Request))

	for k, v := range health.NewHandler(ready).GetRoutes() {
		output[k] = v
	}

	for k, v := range auth.NewAuthHandler(services.UserService).GetRoutes() {
		output[k] = v
	}

	for k, v := range user.NewUserHandler(services.UserService).GetRoutes() {
		output[k] = v
	}

	for k, v := range featureflag.NewFeatureFlagHandler(services.FeatureFlagService, services.UserService).GetRoutes() {
		output[k] = v
	}

	for k, v := range contenthub.NewContenthubHandler(services.ContentHubService).GetRoutes() {
		output[k] = v
	}

	for k, v := range dashboard.NewDashboardHandler().GetRoutes() {
		output[k] = v
	}

	return output
}
