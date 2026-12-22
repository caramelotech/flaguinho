package mongodbtest

import (
	"context"
	"os"
	"testing"

	"github.com/caramelotech/flaguinho/internal/mongodb"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"
)

const uriVariable = "MONGODB_TEST_URI"

func NewDatabase(t testing.TB) *mongo.Database {
	t.Helper()
	uri := os.Getenv(uriVariable)
	if uri == "" {
		t.Skipf("%s is not set", uriVariable)
	}

	client, err := mongodb.Connect(context.Background(), uri)
	if err != nil {
		t.Fatal(err)
	}
	database := client.Database("flaguinho_test_" + uuid.NewString())
	t.Cleanup(func() {
		if err := database.Drop(context.Background()); err != nil {
			t.Error(err)
		}
		if err := client.Disconnect(context.Background()); err != nil {
			t.Error(err)
		}
	})
	return database
}
