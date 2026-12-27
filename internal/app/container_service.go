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
	FeatureFlagService *featureflag.Service
	ContentHubService  *contenthub.Service
	UserService        *user.Service
	// MetricsStore nulo significa métricas desligadas. A spec 004 preenche
	// este campo no boot; até lá o handler responde metrics_disabled.
	MetricsStore flagmetrics.Store
}

func NewServiceContainer(repositories RepositoryContainer) ServiceContainer {
	featureFlagAuditor := audit.NewAuditService(repositories.AuditRepository, domainFeatureFlag)
	contentHubAuditor := audit.NewAuditService(repositories.AuditRepository, domainContentHub)

	return ServiceContainer{
		FeatureFlagService: featureflag.NewFeatureflagService(repositories.FeatureFlagRepository, featureFlagAuditor),
		ContentHubService:  contenthub.NewContentHubService(repositories.ContentHubRepository, contentHubAuditor),
		UserService:        user.NewUserService(repositories.UserRepository),
	}
}
