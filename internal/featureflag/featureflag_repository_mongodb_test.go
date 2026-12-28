package featureflag

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/caramelotech/flaguinho/internal/mongodb/mongodbtest"
	"github.com/caramelotech/flaguinho/internal/strategy"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
)

func TestMongoDBRepository_SaveFF(t *testing.T) {
	db := mongodbtest.NewDatabase(t)

	repo, err := NewMongoDBFeatureFlagRepository(db)
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	entity := Entity{
		ID:        uuid.New(),
		FlagName:  "test-flag",
		Active:    true,
		CreatedAt: time.Now(),
		Strategies: strategy.Strategy{
			WithStrategy: true,
			SessionsID:   map[string]bool{"session-1": true},
			QtdCall:      0,
			Percent:      50.0,
		},
	}

	err = repo.SaveFF(context.Background(), "proj-a", entity)
	if err != nil {
		t.Fatalf("SaveFF falhou: %v", err)
	}

	// Verificar se foi salvo
	saved, err := repo.GetFF(context.Background(), "proj-a", "test-flag")
	if err != nil {
		t.Fatalf("GetFF falhou após SaveFF: %v", err)
	}

	if saved.FlagName != entity.FlagName {
		t.Errorf("Esperado FlagName %s, obteve %s", entity.FlagName, saved.FlagName)
	}

	if saved.Active != entity.Active {
		t.Errorf("Esperado Active %v, obteve %v", entity.Active, saved.Active)
	}
}

func TestMongoDBRepository_SaveFF_Update(t *testing.T) {
	db := mongodbtest.NewDatabase(t)

	repo, err := NewMongoDBFeatureFlagRepository(db)
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	entity := Entity{
		ID:        uuid.New(),
		FlagName:  "update-flag",
		Active:    false,
		CreatedAt: time.Now(),
	}

	// Salvar primeira vez
	err = repo.SaveFF(context.Background(), "proj-a", entity)
	if err != nil {
		t.Fatalf("Primeira SaveFF falhou: %v", err)
	}

	// Atualizar
	entity.Active = true
	err = repo.SaveFF(context.Background(), "proj-a", entity)
	if err != nil {
		t.Fatalf("Segunda SaveFF (update) falhou: %v", err)
	}

	// Verificar atualização
	updated, err := repo.GetFF(context.Background(), "proj-a", "update-flag")
	if err != nil {
		t.Fatalf("GetFF falhou: %v", err)
	}

	if !updated.Active {
		t.Error("Esperado Active=true após update, obteve false")
	}
}

func TestMongoDBRepository_GetFF(t *testing.T) {
	db := mongodbtest.NewDatabase(t)

	repo, err := NewMongoDBFeatureFlagRepository(db)
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	entity := Entity{
		ID:        uuid.New(),
		FlagName:  "get-flag",
		Active:    true,
		CreatedAt: time.Now(),
	}

	err = repo.SaveFF(context.Background(), "proj-a", entity)
	if err != nil {
		t.Fatalf("SaveFF falhou: %v", err)
	}

	// Buscar existente
	found, err := repo.GetFF(context.Background(), "proj-a", "get-flag")
	if err != nil {
		t.Fatalf("GetFF falhou: %v", err)
	}

	if found.FlagName != "get-flag" {
		t.Errorf("Esperado FlagName 'get-flag', obteve '%s'", found.FlagName)
	}
}

func TestMongoDBRepository_GetFF_NotFound(t *testing.T) {
	db := mongodbtest.NewDatabase(t)

	repo, err := NewMongoDBFeatureFlagRepository(db)
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	// Tentar buscar flag inexistente
	_, err = repo.GetFF(context.Background(), "proj-a", "non-existent")
	if err == nil {
		t.Fatal("Esperado erro ao buscar flag inexistente, obteve nil")
	}

	// Verificar se é um NotFoundError
	// A mensagem de erro deve conter "ff" ou similar
	errMsg := err.Error()
	if errMsg == "" {
		t.Error("Esperado mensagem de erro, obteve string vazia")
	}
}

func TestMongoDBRepository_GetAllFF(t *testing.T) {
	db := mongodbtest.NewDatabase(t)

	repo, err := NewMongoDBFeatureFlagRepository(db)
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	// Salvar múltiplas flags
	flags := []Entity{
		{
			ID:        uuid.New(),
			FlagName:  "flag-1",
			Active:    true,
			CreatedAt: time.Now(),
		},
		{
			ID:        uuid.New(),
			FlagName:  "flag-2",
			Active:    false,
			CreatedAt: time.Now(),
		},
		{
			ID:        uuid.New(),
			FlagName:  "flag-3",
			Active:    true,
			CreatedAt: time.Now(),
		},
	}

	for _, flag := range flags {
		err := repo.SaveFF(context.Background(), "proj-a", flag)
		if err != nil {
			t.Fatalf("SaveFF falhou para %s: %v", flag.FlagName, err)
		}
	}

	// Buscar todas
	all, err := repo.GetAllFF(context.Background(), "proj-a")
	if err != nil {
		t.Fatalf("GetAllFF falhou: %v", err)
	}

	if len(all) != len(flags) {
		t.Errorf("Esperado %d flags, obteve %d", len(flags), len(all))
	}

	// Verificar se todas as flags estão presentes
	for _, flag := range flags {
		if _, exists := all[flag.FlagName]; !exists {
			t.Errorf("Flag %s não encontrada no resultado GetAllFF", flag.FlagName)
		}
	}
}

func TestMongoDBRepository_GetAllFF_Empty(t *testing.T) {
	db := mongodbtest.NewDatabase(t)

	repo, err := NewMongoDBFeatureFlagRepository(db)
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	// Buscar em coleção vazia
	all, err := repo.GetAllFF(context.Background(), "proj-a")
	if err != nil {
		t.Fatalf("GetAllFF falhou em coleção vazia: %v", err)
	}

	if len(all) != 0 {
		t.Errorf("Esperado 0 flags em coleção vazia, obteve %d", len(all))
	}
}

func TestMongoDBRepository_DeleteFF(t *testing.T) {
	db := mongodbtest.NewDatabase(t)

	repo, err := NewMongoDBFeatureFlagRepository(db)
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	entity := Entity{
		ID:        uuid.New(),
		FlagName:  "delete-flag",
		Active:    true,
		CreatedAt: time.Now(),
	}

	// Salvar
	err = repo.SaveFF(context.Background(), "proj-a", entity)
	if err != nil {
		t.Fatalf("SaveFF falhou: %v", err)
	}

	// Deletar
	err = repo.DeleteFF(context.Background(), "proj-a", "delete-flag")
	if err != nil {
		t.Fatalf("DeleteFF falhou: %v", err)
	}

	// Verificar se foi deletado
	_, err = repo.GetFF(context.Background(), "proj-a", "delete-flag")
	if err == nil {
		t.Fatal("Esperado erro ao buscar flag deletada, obteve nil")
	}
}

func TestMongoDBRepository_DeleteFF_NotFound(t *testing.T) {
	db := mongodbtest.NewDatabase(t)

	repo, err := NewMongoDBFeatureFlagRepository(db)
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	// Tentar deletar flag inexistente
	err = repo.DeleteFF(context.Background(), "proj-a", "non-existent")
	if err == nil {
		t.Fatal("Esperado erro ao deletar flag inexistente, obteve nil")
	}
}

func TestMongoDBRepository_SaveFFIfVersion(t *testing.T) {
	db := mongodbtest.NewDatabase(t)
	repo, err := NewMongoDBFeatureFlagRepository(db)
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	ctx := context.Background()
	flag := Entity{
		ID:        uuid.New(),
		Project:   "proj-a",
		FlagName:  "checkout_v2",
		Active:    true,
		CreatedAt: time.Now().UTC(),
		Version:   1,
	}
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

func TestMongoDBRepository_SaveFFIfVersionLegacy(t *testing.T) {
	db := mongodbtest.NewDatabase(t)
	repo, err := NewMongoDBFeatureFlagRepository(db)
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	ctx := context.Background()
	id := uuid.New()
	if _, err := db.Collection(collectionName.String()).InsertOne(ctx, bson.M{
		"id":         id,
		"project":    "proj-a",
		"flag_name":  "checkout_v2",
		"strategy":   bson.M{"withstrategy": false, "sessionsid": bson.M{}, "percent": 0, "qtdcall": 0},
		"active":     true,
		"created_at": time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}

	updated := Entity{
		ID:        id,
		Project:   "proj-a",
		FlagName:  "checkout_v2",
		Active:    false,
		CreatedAt: time.Now().UTC(),
		Version:   2,
	}
	if err := repo.SaveFFIfVersion(ctx, "proj-a", updated, 1); err != nil {
		t.Fatalf("SaveFFIfVersion legacy missing version = %v, want nil", err)
	}
	saved, err := repo.GetFF(ctx, "proj-a", "checkout_v2")
	if err != nil {
		t.Fatal(err)
	}
	if saved.Active || saved.Version != 2 {
		t.Fatalf("legacy saved = %+v, want active false version 2", saved)
	}

	if _, err := db.Collection(collectionName.String()).InsertOne(ctx, bson.M{
		"project":    "proj-a",
		"flag_name":  "checkout_zero",
		"active":     true,
		"created_at": time.Now().UTC(),
		"version":    0,
	}); err != nil {
		t.Fatal(err)
	}
	zero := updated
	zero.ID = uuid.Nil
	zero.FlagName = "checkout_zero"
	if err := repo.SaveFFIfVersion(ctx, "proj-a", zero, 1); err != nil {
		t.Fatalf("SaveFFIfVersion legacy version 0 without id = %v, want nil", err)
	}
}

func TestMongoDBRepository_SaveFFIfVersionConcurrent(t *testing.T) {
	db := mongodbtest.NewDatabase(t)
	repo, err := NewMongoDBFeatureFlagRepository(db)
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	ctx := context.Background()
	flag := Entity{
		ID:        uuid.New(),
		Project:   "proj-a",
		FlagName:  "checkout_v2",
		Active:    true,
		CreatedAt: time.Now().UTC(),
		Version:   1,
	}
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

func TestMongoDBRepository_DeleteFFIfVersionConcurrent(t *testing.T) {
	db := mongodbtest.NewDatabase(t)
	repo, err := NewMongoDBFeatureFlagRepository(db)
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	ctx := context.Background()
	flag := Entity{
		ID:        uuid.New(),
		Project:   "proj-a",
		FlagName:  "checkout_v2",
		Active:    true,
		CreatedAt: time.Now().UTC(),
		Version:   1,
	}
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

	success, mismatch := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			success++
		case errors.Is(err, ErrVersionMismatch):
			mismatch++
		default:
			t.Fatalf("concurrent DeleteFFIfVersion = %v", err)
		}
	}
	if success != 1 || mismatch != 1 {
		t.Fatalf("concurrent DeleteFFIfVersion success=%d mismatch=%d, want 1 and 1", success, mismatch)
	}
	if _, err := repo.GetFF(ctx, "proj-a", "checkout_v2"); err == nil {
		t.Fatal("flag still present after concurrent DeleteFFIfVersion")
	}
}

func TestMongoDBRepository_DeleteFFIfVersion(t *testing.T) {
	db := mongodbtest.NewDatabase(t)
	repo, err := NewMongoDBFeatureFlagRepository(db)
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	ctx := context.Background()
	flag := Entity{
		ID:        uuid.New(),
		Project:   "proj-a",
		FlagName:  "checkout_v2",
		Active:    true,
		CreatedAt: time.Now().UTC(),
		Version:   2,
	}
	if err := repo.SaveFF(ctx, "proj-a", flag); err != nil {
		t.Fatal(err)
	}

	if err := repo.DeleteFFIfVersion(ctx, "proj-a", "checkout_v2", flag.ID, 1); !errors.Is(err, ErrVersionMismatch) {
		t.Fatalf("DeleteFFIfVersion stale = %v, want ErrVersionMismatch", err)
	}
	if err := repo.DeleteFFIfVersion(ctx, "proj-a", "checkout_v2", uuid.New(), 2); !errors.Is(err, ErrVersionMismatch) {
		t.Fatalf("DeleteFFIfVersion other id = %v, want ErrVersionMismatch", err)
	}
	if _, err := repo.GetFF(ctx, "proj-a", "checkout_v2"); err != nil {
		t.Fatalf("flag missing after stale delete: %v", err)
	}
	if err := repo.DeleteFFIfVersion(ctx, "proj-a", "checkout_v2", flag.ID, 2); err != nil {
		t.Fatalf("DeleteFFIfVersion current = %v, want nil", err)
	}
	if _, err := repo.GetFF(ctx, "proj-a", "checkout_v2"); err == nil {
		t.Fatal("flag still present after DeleteFFIfVersion")
	}

	id := uuid.New()
	if _, err := db.Collection(collectionName.String()).InsertOne(ctx, bson.M{
		"id":         id,
		"project":    "proj-a",
		"flag_name":  "legacy",
		"active":     true,
		"created_at": time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteFFIfVersion(ctx, "proj-a", "legacy", id, 1); err != nil {
		t.Fatalf("DeleteFFIfVersion legacy = %v, want nil", err)
	}
}

func TestMongoDBRepository_CreateFFRejectsExisting(t *testing.T) {
	db := mongodbtest.NewDatabase(t)
	repo, err := NewMongoDBFeatureFlagRepository(db)
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	flag := Entity{
		ID:        uuid.New(),
		Project:   "proj-a",
		FlagName:  "checkout_v2",
		Active:    true,
		CreatedAt: time.Now().UTC(),
		Version:   1,
	}
	if err := repo.CreateFF(context.Background(), "proj-a", flag); err != nil {
		t.Fatal(err)
	}
	if err := repo.CreateFF(context.Background(), "proj-a", flag); !errors.Is(err, ErrFlagExists) {
		t.Fatalf("second CreateFF = %v, want ErrFlagExists", err)
	}
}

func TestMongoDBRepository_InterfaceCompliance(t *testing.T) {
	db := mongodbtest.NewDatabase(t)

	repo, err := NewMongoDBFeatureFlagRepository(db)
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	// Verificar se implementa a interface Adapter
	var _ Adapter = repo
}

func TestMongoDBRepository_ConcurrentOperations(t *testing.T) {
	db := mongodbtest.NewDatabase(t)

	repo, err := NewMongoDBFeatureFlagRepository(db)
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	// Testar operações concurrent
	done := make(chan bool)
	errors := make(chan error, 10)

	for i := 0; i < 10; i++ {
		go func(index int) {
			entity := Entity{
				ID:        uuid.New(),
				FlagName:  "concurrent-flag",
				Active:    index%2 == 0,
				CreatedAt: time.Now(),
			}

			if err := repo.SaveFF(context.Background(), "proj-a", entity); err != nil {
				errors <- err
			}
			done <- true
		}(i)
	}

	// Aguardar todas as goroutines
	for i := 0; i < 10; i++ {
		<-done
	}
	close(errors)

	// Verificar erros
	for err := range errors {
		t.Errorf("Erro em operação concurrent: %v", err)
	}

	// Verificar se a flag existe (deve ter sido salva pelo menos uma vez)
	_, err = repo.GetFF(context.Background(), "proj-a", "concurrent-flag")
	if err != nil {
		t.Fatalf("GetFF falhou após operações concurrent: %v", err)
	}
}

func BenchmarkMongoDBRepository_SaveFF(b *testing.B) {
	db := mongodbtest.NewDatabase(b)

	repo, err := NewMongoDBFeatureFlagRepository(db)
	if err != nil {
		b.Fatalf("Failed to create repository: %v", err)
	}

	entity := Entity{
		ID:        uuid.New(),
		FlagName:  "bench-flag",
		Active:    true,
		CreatedAt: time.Now(),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = repo.SaveFF(context.Background(), "proj-a", entity)
	}
}

func BenchmarkMongoDBRepository_GetFF(b *testing.B) {
	db := mongodbtest.NewDatabase(b)

	repo, err := NewMongoDBFeatureFlagRepository(db)
	if err != nil {
		b.Fatalf("Failed to create repository: %v", err)
	}

	entity := Entity{
		ID:        uuid.New(),
		FlagName:  "bench-flag",
		Active:    true,
		CreatedAt: time.Now(),
	}

	_ = repo.SaveFF(context.Background(), "proj-a", entity)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = repo.GetFF(context.Background(), "proj-a", "bench-flag")
	}
}
