package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/caramelotech/flaguinho/internal/app"
	"github.com/caramelotech/flaguinho/internal/env"
	"github.com/caramelotech/flaguinho/internal/flagmetrics"
	"github.com/caramelotech/flaguinho/internal/mongodb"
	"go.mongodb.org/mongo-driver/mongo"
)

const shutdownTimeout = 10 * time.Second

func main() {
	env.Init()
	environment := env.Get()
	if _, _, _, err := environment.MetricsMongo(); err != nil {
		log.Fatal(err)
	}
	if err := run(environment); err != nil {
		log.Fatal(err)
	}
}

func run(environment *env.Environment) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	repositories, _, closeRepositories, err := openRepositories(ctx, environment)
	if err != nil {
		return err
	}
	defer closeRepositories()

	services := app.NewServiceContainer(repositories)
	if err := services.UserService.SeedFirstAdmins(ctx, environment.AdminUsers); err != nil {
		return err
	}
	if err := services.UserService.MigrateLegacyUsers(ctx); err != nil {
		return err
	}

	return serve(ctx, &http.Server{
		Addr:              ":" + environment.Port,
		Handler:           app.NewRouter(services, repositories.Ready),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	})
}

func openRepositories(ctx context.Context, environment *env.Environment) (app.RepositoryContainer, flagmetrics.Store, func(), error) {
	metricsURI, metricsName, metricsEnabled, err := environment.MetricsMongo()
	if err != nil {
		return app.RepositoryContainer{}, nil, nil, err
	}

	var (
		repositories app.RepositoryContainer
		client       *mongo.Client
		closeFn      = func() {}
	)

	if environment.RepositoryType == env.RepositoryJSONFile {
		if err := env.PrepareDataFiles(env.FilesPaths); err != nil {
			return app.RepositoryContainer{}, nil, nil, fmt.Errorf("prepare data files: %w", err)
		}
		repositories = app.NewRepositoryContainer()
	} else {
		client, err = mongodb.Connect(ctx, environment.MongoDBURI)
		if err != nil {
			return app.RepositoryContainer{}, nil, nil, err
		}
		repositories = app.NewRepositoryContainerMongodb(client, environment.MongoDBName)
		closeFn = func() { disconnectMongo(client) }
	}

	if !metricsEnabled {
		return repositories, nil, closeFn, nil
	}

	if client == nil {
		client, err = mongodb.Connect(ctx, metricsURI)
		if err != nil {
			return app.RepositoryContainer{}, nil, nil, err
		}
		closeFn = func() { disconnectMongo(client) }
	}

	store, err := flagmetrics.NewMongoDBStore(client.Database(metricsName))
	if err != nil {
		closeFn()
		return app.RepositoryContainer{}, nil, nil, err
	}

	repositories.MetricsStore = store
	repositories.Ready = readyWithMetrics(repositories.Ready, store)
	return repositories, store, closeFn, nil
}

func readyWithMetrics(flagsReady func(context.Context) error, store flagmetrics.Store) func(context.Context) error {
	return func(ctx context.Context) error {
		if flagsReady != nil {
			if err := flagsReady(ctx); err != nil {
				return err
			}
		}
		return store.Ready(ctx)
	}
}

func disconnectMongo(client *mongo.Client) {
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := client.Disconnect(ctx); err != nil {
		log.Printf("disconnect from MongoDB: %v", err)
	}
}

func serve(ctx context.Context, server *http.Server) error {
	listenError := make(chan error, 1)
	go func() {
		log.Printf("[*] Server starting at %s", server.Addr)
		listenError <- server.ListenAndServe()
	}()

	select {
	case err := <-listenError:
		return fmt.Errorf("server: %w", err)
	case <-ctx.Done():
	}

	log.Print("[*] Shutting down server...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}
	log.Print("[*] Server stopped")
	return nil
}
