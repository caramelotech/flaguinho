package featureflag

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/caramelotech/flaguinho/internal/env"
	"github.com/google/uuid"
)

var legacyID = uuid.MustParse("7c9e6679-7425-40de-944b-e07fc1f90ae7")

func jsonfileRepo(t *testing.T) *Repository {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := env.PrepareDataFiles([]string{env.FilePath}); err != nil {
		t.Fatal(err)
	}
	return NewFeatureFlagRepository()
}

func sampleFlag(name string, version Version) Entity {
	return Entity{
		ID:        uuid.New(),
		Project:   "proj-a",
		FlagName:  name,
		Active:    true,
		CreatedAt: time.Now().UTC(),
		Version:   version,
	}
}

func TestJSONFileRepository_SaveFFIfVersion(t *testing.T) {
	repo := jsonfileRepo(t)
	ctx := context.Background()
	flag := sampleFlag("checkout_v2", 1)
	if err := repo.SaveFF(ctx, "proj-a", flag); err != nil {
		t.Fatal(err)
	}

	updated := flag
	updated.Active = false
	updated.Version = 2
	if err := repo.SaveFFIfVersion(ctx, "proj-a", updated, 1); err != nil {
		t.Fatalf("SaveFFIfVersion current = %v, want nil", err)
	}
	saved, err := repo.GetFF(ctx, "proj-a", "checkout_v2")
	if err != nil {
		t.Fatal(err)
	}
	if saved.Active || saved.Version != 2 {
		t.Fatalf("saved = %+v, want active false version 2", saved)
	}

	recreated := saved
	recreated.ID = uuid.New()
	recreated.Version = 3
	if err := repo.SaveFFIfVersion(ctx, "proj-a", recreated, 2); !errors.Is(err, ErrVersionMismatch) {
		t.Fatalf("SaveFFIfVersion other id = %v, want ErrVersionMismatch", err)
	}

	stale := saved
	stale.Active = true
	stale.Version = 2
	if err := repo.SaveFFIfVersion(ctx, "proj-a", stale, 1); !errors.Is(err, ErrVersionMismatch) {
		t.Fatalf("SaveFFIfVersion stale = %v, want ErrVersionMismatch", err)
	}
	saved, err = repo.GetFF(ctx, "proj-a", "checkout_v2")
	if err != nil {
		t.Fatal(err)
	}
	if saved.Active || saved.Version != 2 {
		t.Fatalf("after stale = %+v, want unchanged active false version 2", saved)
	}
}

func TestJSONFileRepository_SaveFFIfVersionLegacy(t *testing.T) {
	repo := jsonfileRepo(t)
	content := `{
  "proj-a": {
    "checkout_v2": {
      "id": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
      "project": "proj-a",
      "flag_name": "checkout_v2",
      "strategy": {"with_strategy": false, "session_id": {}, "percent": 0, "qtd_call": 0},
      "active": true,
      "created_at": "2026-12-27T12:00:00Z"
    }
  }
}`
	if err := os.WriteFile(env.FilePath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	updated := sampleFlag("checkout_v2", 2)
	updated.ID = legacyID
	updated.Active = false
	if err := repo.SaveFFIfVersion(context.Background(), "proj-a", updated, 1); err != nil {
		t.Fatalf("SaveFFIfVersion legacy = %v, want nil", err)
	}
	saved, err := repo.GetFF(context.Background(), "proj-a", "checkout_v2")
	if err != nil {
		t.Fatal(err)
	}
	if saved.Active || saved.Version != 2 {
		t.Fatalf("legacy saved = %+v, want active false version 2", saved)
	}
}

func TestJSONFileRepository_SaveFFIfVersionConcurrent(t *testing.T) {
	repo := jsonfileRepo(t)
	ctx := context.Background()
	flag := sampleFlag("checkout_v2", 1)
	if err := repo.SaveFF(ctx, "proj-a", flag); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			updated := flag
			updated.Active = i == 0
			updated.Version = 2
			errs[i] = repo.SaveFFIfVersion(ctx, "proj-a", updated, 1)
		}(i)
	}
	wg.Wait()

	success, mismatch := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			success++
		case errors.Is(err, ErrVersionMismatch):
			mismatch++
		default:
			t.Fatalf("concurrent SaveFFIfVersion = %v", err)
		}
	}
	if success != 1 || mismatch != 1 {
		t.Fatalf("concurrent SaveFFIfVersion success=%d mismatch=%d, want 1 and 1", success, mismatch)
	}
}

func TestJSONFileRepository_DeleteFFIfVersion(t *testing.T) {
	repo := jsonfileRepo(t)
	ctx := context.Background()
	flag := sampleFlag("checkout_v2", 1)
	if err := repo.SaveFF(ctx, "proj-a", flag); err != nil {
		t.Fatal(err)
	}

	if err := repo.DeleteFFIfVersion(ctx, "proj-a", "checkout_v2", flag.ID, 2); !errors.Is(err, ErrVersionMismatch) {
		t.Fatalf("DeleteFFIfVersion stale = %v, want ErrVersionMismatch", err)
	}
	if err := repo.DeleteFFIfVersion(ctx, "proj-a", "checkout_v2", uuid.New(), 1); !errors.Is(err, ErrVersionMismatch) {
		t.Fatalf("DeleteFFIfVersion other id = %v, want ErrVersionMismatch", err)
	}
	if _, err := repo.GetFF(ctx, "proj-a", "checkout_v2"); err != nil {
		t.Fatalf("flag missing after stale delete: %v", err)
	}

	if err := repo.DeleteFFIfVersion(ctx, "proj-a", "checkout_v2", flag.ID, 1); err != nil {
		t.Fatalf("DeleteFFIfVersion current = %v, want nil", err)
	}
	if _, err := repo.GetFF(ctx, "proj-a", "checkout_v2"); err == nil {
		t.Fatal("flag still present after DeleteFFIfVersion")
	}
}

func TestJSONFileRepository_DeleteFFIfVersionConcurrent(t *testing.T) {
	repo := jsonfileRepo(t)
	ctx := context.Background()
	flag := sampleFlag("checkout_v2", 1)
	if err := repo.SaveFF(ctx, "proj-a", flag); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs[i] = repo.DeleteFFIfVersion(ctx, "proj-a", "checkout_v2", flag.ID, 1)
		}(i)
	}
	wg.Wait()

	success, refused := 0, 0
	for _, err := range errs {
		if err == nil {
			success++
			continue
		}
		refused++
	}
	if success != 1 || refused != 1 {
		t.Fatalf("concurrent DeleteFFIfVersion success=%d refused=%d, want 1 and 1", success, refused)
	}
	if _, err := repo.GetFF(ctx, "proj-a", "checkout_v2"); err == nil {
		t.Fatal("flag still present after concurrent DeleteFFIfVersion")
	}
}

func TestJSONFileRepository_DeleteFFIfVersionLegacy(t *testing.T) {
	repo := jsonfileRepo(t)
	content := `{
  "proj-a": {
    "checkout_v2": {
      "id": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
      "project": "proj-a",
      "flag_name": "checkout_v2",
      "strategy": {"with_strategy": false, "session_id": {}, "percent": 0, "qtd_call": 0},
      "active": true,
      "created_at": "2026-12-27T12:00:00Z"
    }
  }
}`
	if err := os.WriteFile(env.FilePath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteFFIfVersion(context.Background(), "proj-a", "checkout_v2", legacyID, 1); err != nil {
		t.Fatalf("DeleteFFIfVersion legacy = %v, want nil", err)
	}
}

func TestJSONFileRepository_CreateFFRejectsExisting(t *testing.T) {
	repo := jsonfileRepo(t)
	ctx := context.Background()
	flag := sampleFlag("checkout_v2", 1)
	if err := repo.CreateFF(ctx, "proj-a", flag); err != nil {
		t.Fatal(err)
	}
	if err := repo.CreateFF(ctx, "proj-a", flag); !errors.Is(err, ErrFlagExists) {
		t.Fatalf("second CreateFF = %v, want ErrFlagExists", err)
	}
}
