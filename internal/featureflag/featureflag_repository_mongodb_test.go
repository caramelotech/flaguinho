package featureflag

import (
	"context"
	"testing"
	"time"

	"github.com/caramelotech/flaguinho/internal/mongodb/mongodbtest"
	"github.com/caramelotech/flaguinho/internal/strategy"
	"github.com/google/uuid"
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
