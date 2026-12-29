package audit

import (
	"context"
	"encoding/json"
	"os"
	"sort"
	"sync"

	"github.com/caramelotech/flaguinho/internal/env"
	"github.com/caramelotech/flaguinho/internal/jsonfile"
)

type Repository struct {
	mu sync.RWMutex
}

func NewAuditRepository() *Repository {
	return &Repository{}
}

func (r *Repository) readStore() ([]Entity, error) {
	b, err := os.ReadFile(env.FilePathAuditLog)
	if err != nil {
		if os.IsNotExist(err) {
			return []Entity{}, nil
		}
		return nil, err
	}

	if len(b) == 0 {
		return []Entity{}, nil
	}

	var store []Entity
	if err := json.Unmarshal(b, &store); err != nil {
		return nil, err
	}

	return store, nil
}

func (r *Repository) writeStore(store []Entity) error {
	b, err := json.Marshal(store)
	if err != nil {
		return err
	}

	// jsonfile.Write substitui o arquivo por rename. Abrir para escrita antes
	// faz um audit_log só de leitura falhar a gravação, e a consulta continua lendo.
	if err := requireWritableAuditLog(env.FilePathAuditLog); err != nil {
		return err
	}

	return jsonfile.Write(env.FilePathAuditLog, b)
}

func requireWritableAuditLog(path string) error {
	file, err := os.OpenFile(path, os.O_WRONLY, 0)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return file.Close()
}

// Record é sempre um append — não há chave natural para sobrescrever
// (diferente dos demais repositórios jsonfile do projeto).
func (r *Repository) Record(ctx context.Context, entry Entity) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	store, err := r.readStore()
	if err != nil {
		return err
	}

	store = append(store, entry)

	return r.writeStore(store)
}

// History relê a lista inteira, filtra domínio, project e chave, ordena da
// entrada mais recente para a mais antiga e corta a página pedida.
func (r *Repository) History(ctx context.Context, domain, project, entityKey string, page, limit int) ([]Entity, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	store, err := r.readStore()
	if err != nil {
		return nil, 0, err
	}

	matched := make([]Entity, 0)
	for _, entry := range store {
		if entry.Domain == domain && entry.Project == project && entry.EntityKey == entityKey {
			matched = append(matched, entry)
		}
	}

	sort.Slice(matched, func(i, j int) bool {
		if !matched[i].CreatedAt.Equal(matched[j].CreatedAt) {
			return matched[i].CreatedAt.After(matched[j].CreatedAt)
		}
		return matched[i].ID.String() > matched[j].ID.String()
	})

	total := len(matched)
	start := (page - 1) * limit
	if start > total {
		start = total
	}
	end := start + limit
	if end > total {
		end = total
	}

	return matched[start:end], total, nil
}
