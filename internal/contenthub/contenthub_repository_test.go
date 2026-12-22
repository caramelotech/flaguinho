package contenthub

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/caramelotech/flaguinho/sdk/stg"
)

func TestContentHubRepository(t *testing.T) {
	contenthubPath := filepath.Join(t.TempDir(), "contenthub.json")
	if err := os.WriteFile(contenthubPath, []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	repo := NewContentHubRepository(contenthubPath)

	// Arrange
	testCases := []struct {
		Name       string
		Contenthub Entity
		IsError    bool
	}{
		{
			Name: "Should be able to save content hub",
			Contenthub: NewEntity(
				true,
				"test",
				"test",
				"test",
				stg.SessionsStrategies{
					{SessionID: "default", Response: "default-value"},
				},
				stg.BalancerStrategy{
					{Weight: 50, Response: "response-a"},
					{Weight: 50, Response: "response-b"},
				},
			),
			IsError: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			ctx := context.Background()
			// Act
			err := repo.SaveContentHub(ctx, tc.Contenthub)

			// Assert
			if err != nil {
				t.Errorf("SaveContentHub() error = %v, wantErr %v", err, false)
			}

			results, err := repo.GetAllContentHub(ctx)
			_, ok := results[tc.Contenthub.Variable]
			if !ok {
				t.Errorf("Not found contenthub with key: %s", tc.Contenthub.Variable)
			}
		})
	}

}
