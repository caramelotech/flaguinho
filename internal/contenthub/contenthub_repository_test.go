package contenthub

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"sync"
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

func TestContentHubRepository_ConcurrentSaves(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "contenthub.json")
	if err := os.WriteFile(path, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	repo := NewContentHubRepository(path)

	const total = 20
	var wg sync.WaitGroup
	for i := range total {
		wg.Go(func() {
			if err := repo.SaveContentHub(t.Context(), Entity{Variable: strconv.Itoa(i)}); err != nil {
				t.Errorf("SaveContentHub() error = %v", err)
			}
		})
	}
	wg.Wait()

	contents, err := repo.GetAllContentHub(t.Context())
	if err != nil || len(contents) != total {
		t.Errorf("GetAllContentHub() = %d contents, %v; want %d, no update lost", len(contents), err, total)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("found %d files, want no temporary file left", len(entries))
	}
}
