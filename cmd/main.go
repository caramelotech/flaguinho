package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/caramelotech/flaguinho/internal/app"
	"github.com/caramelotech/flaguinho/internal/env"
	"github.com/caramelotech/flaguinho/internal/middlewares"
	"github.com/caramelotech/flaguinho/internal/user"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func init() {
	env.Init()
	// Os arquivos JSON só são usados pelo repositório jsonfile; evitamos
	// criá-los (e falhar caso o caminho seja um diretório) quando o backend
	// for MongoDB.
	if env.Get().RepositoryType == "jsonfile" {
		if err := env.PrepareDataFiles(env.FilesPaths); err != nil {
			log.Fatal(err)
		}
	}
}

func main() {
	environment := env.Get()

	var repositories app.RepositoryContainer
	if environment.RepositoryType == "jsonfile" {
		repositories = app.NewRepositoryContainer()
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		clientOptions := options.Client().ApplyURI(environment.MongoDBURI)
		client, err := mongo.Connect(ctx, clientOptions)
		if err != nil {
			log.Fatalf("Failed to connect to MongoDB: %v", err)
		}

		// Ping MongoDB to verify connection
		if err := client.Ping(ctx, nil); err != nil {
			log.Fatalf("Failed to ping MongoDB: %v", err)
		}

		defer client.Disconnect(ctx)

		repositories = app.NewRepositoryContainerMongodb(client, environment.MongoDBName)
	}

	services := app.NewServiceContainer(repositories)

	seedAdminUsers(context.Background(), services.UserService, environment.AdminUsers)

	mux := http.NewServeMux()
	handlers := app.NewHandlers(services)
	for path, handler := range handlers {
		// mux.HandleFunc(path, middlewares.Authorization(handler))
		mux.HandleFunc(path, middlewares.Logger(handler))
	}

	server := &http.Server{
		Addr:    ":3000",
		Handler: mux,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Print("[*] Server started at :3000")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	<-stop
	log.Print("\n[*] Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Print("[*] Server stopped")
}

// seedAdminUsers cria os usuários de ADMIN_USERS somente se a coleção/arquivo
// de usuários estiver vazio (bootstrap do primeiro usuário — spec 003 §4.2).
// Uma vez que exista pelo menos um usuário, ADMIN_USERS é ignorado em
// deploys subsequentes, mesmo que continue preenchido.
func seedAdminUsers(ctx context.Context, users *user.Service, seed map[string]string) {
	existing, err := users.List(ctx)
	if err != nil {
		log.Fatalf("failed to check existing users: %v", err)
	}

	if len(existing) > 0 {
		return
	}

	for email, hash := range seed {
		if err := users.Seed(ctx, email, hash); err != nil {
			log.Fatalf("failed to seed admin user %s: %v", email, err)
		}
		log.Printf("[bootstrap] seeded admin user via ADMIN_USERS: %s", email)
	}
}
