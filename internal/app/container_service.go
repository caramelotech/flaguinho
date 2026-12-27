package app

import (
	"github.com/caramelotech/flaguinho/internal/audit"
	"github.com/caramelotech/flaguinho/internal/contenthub"
	"github.com/caramelotech/flaguinho/internal/featureflag"
	"github.com/caramelotech/flaguinho/internal/flagmetrics"
	"github.com/caramelotech/flaguinho/internal/user"
)

const (
	domainFeatureFlag = "feature_flag"
	domainContentHub  = "content_hub"
)

type ServiceContainer struct {
	FeatureFlagService    *featureflag.Service
	FeatureFlagRepository featureflag.Adapter
	ContentHubService     *contenthub.Service
	UserService           *user.Service
	// MetricsStore nulo significa métricas desligadas.
	MetricsStore flagmetrics.Store
}

func NewServiceContainer(repositories RepositoryContainer) ServiceContainer {
	featureFlagAuditor := audit.NewAuditService(repositories.AuditRepository, domainFeatureFlag)
	contentHubAuditor := audit.NewAuditService(repositories.AuditRepository, domainContentHub)

	return ServiceContainer{
		FeatureFlagService:    featureflag.NewFeatureflagService(repositories.FeatureFlagRepository, featureFlagAuditor),
		FeatureFlagRepository: repositories.FeatureFlagRepository,
		ContentHubService:     contenthub.NewContentHubService(repositories.ContentHubRepository, contentHubAuditor),
		UserService:           user.NewUserService(repositories.UserRepository),
		MetricsStore:          repositories.MetricsStore,
	}
}
