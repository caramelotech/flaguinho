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
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	mongoTimeout    = 10 * time.Second
	shutdownTimeout = 10 * time.Second
)

func main() {
	env.Init()
	if err := run(env.Get()); err != nil {
		log.Fatal(err)
	}
}

func run(environment *env.Environment) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	repositories, closeRepositories, err := openRepositories(ctx, environment)
	if err != nil {
		return err
	}
	defer closeRepositories()

	services := app.NewServiceContainer(repositories)
	if err := services.UserService.SeedFirstAdmins(ctx, environment.AdminUsers); err != nil {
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

func openRepositories(ctx context.Context, environment *env.Environment) (app.RepositoryContainer, func(), error) {
	if environment.RepositoryType == env.RepositoryJSONFile {
		if err := env.PrepareDataFiles(env.FilesPaths); err != nil {
			return app.RepositoryContainer{}, nil, fmt.Errorf("prepare data files: %w", err)
		}
		return app.NewRepositoryContainer(), func() {}, nil
	}

	client, err := connectMongo(ctx, environment.MongoDBURI)
	if err != nil {
		return app.RepositoryContainer{}, nil, err
	}
	return app.NewRepositoryContainerMongodb(client, environment.MongoDBName), func() { disconnectMongo(client) }, nil
}

func connectMongo(ctx context.Context, uri string) (*mongo.Client, error) {
	ctx, cancel := context.WithTimeout(ctx, mongoTimeout)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, fmt.Errorf("connect to MongoDB: %w", err)
	}
	if err := client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("ping MongoDB: %w", err)
	}
	return client, nil
}

func disconnectMongo(client *mongo.Client) {
	ctx, cancel := context.WithTimeout(context.Background(), mongoTimeout)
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
