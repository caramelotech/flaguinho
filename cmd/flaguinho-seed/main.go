package main

import (
	"context"
	"log"

	"github.com/caramelotech/flaguinho/internal/app"
	"github.com/caramelotech/flaguinho/internal/env"
	"github.com/caramelotech/flaguinho/internal/mongodb"
)

func main() {
	env.Init()
	environment := env.Get()
	ctx := context.Background()

	var repositories app.RepositoryContainer
	if environment.RepositoryType == env.RepositoryJSONFile {
		if err := env.PrepareDataFiles(env.FilesPaths); err != nil {
			log.Fatal(err)
		}
		repositories = app.NewRepositoryContainer()
	} else {
		client, err := mongodb.Connect(ctx, environment.MongoDBURI)
		if err != nil {
			log.Fatal(err)
		}
		defer client.Disconnect(ctx)
		repositories = app.NewRepositoryContainerMongodb(client, environment.MongoDBName)
	}

	services := app.NewServiceContainer(repositories)
	if err := services.UserService.MigrateLegacyUsers(ctx); err != nil {
		log.Fatal(err)
	}
}
