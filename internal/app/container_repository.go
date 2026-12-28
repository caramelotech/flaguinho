package app

import (
	"context"

	"github.com/caramelotech/flaguinho/internal/audit"
	"github.com/caramelotech/flaguinho/internal/contenthub"
	"github.com/caramelotech/flaguinho/internal/env"
	"github.com/caramelotech/flaguinho/internal/featureflag"
	"github.com/caramelotech/flaguinho/internal/flagmetrics"
	"github.com/caramelotech/flaguinho/internal/user"
	"go.mongodb.org/mongo-driver/mongo"
)

type RepositoryContainer struct {
	FeatureFlagRepository featureflag.Adapter
	ContentHubRepository  contenthub.Adapter
	UserRepository        user.Adapter
	AuditRepository       audit.Adapter
	MetricsStore          flagmetrics.Store
	// Ready reporta se o banco responde (GET /ready).
	Ready func(ctx context.Context) error
}

func NewRepositoryContainer() RepositoryContainer {
	return RepositoryContainer{
		FeatureFlagRepository: featureflag.NewFeatureFlagRepository(),
		ContentHubRepository:  contenthub.NewContentHubRepository(env.FilePathContentHub),
		UserRepository:        user.NewUserRepository(),
		AuditRepository:       audit.NewAuditRepository(),
		Ready:                 func(context.Context) error { return nil },
	}
}

func NewRepositoryContainerMongodb(client *mongo.Client, mongodbName string) RepositoryContainer {
	database := client.Database(mongodbName)

	featureFlagRepository, err := featureflag.NewMongoDBFeatureFlagRepository(database)
	if err != nil {
		panic(err)
	}

	contentHubRepository, err := contenthub.NewMongoDBContentHubRepository(database)
	if err != nil {
		panic(err)
	}

	userRepository, err := user.NewMongoDBUserRepository(database)
	if err != nil {
		panic(err)
	}

	auditRepository, err := audit.NewMongoDBAuditRepository(database)
	if err != nil {
		panic(err)
	}

	return RepositoryContainer{
		FeatureFlagRepository: featureFlagRepository,
		ContentHubRepository:  contentHubRepository,
		UserRepository:        userRepository,
		AuditRepository:       auditRepository,
		Ready:                 func(ctx context.Context) error { return client.Ping(ctx, nil) },
	}
}
