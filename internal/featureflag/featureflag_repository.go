package featureflag

import (
	"context"
	"encoding/json"
	"os"
	"sort"
	"sync"

	"github.com/caramelotech/flaguinho/internal/env"
	"github.com/caramelotech/flaguinho/internal/errorutils"
	"github.com/caramelotech/flaguinho/internal/jsonfile"
)

type Repository struct {
	mu sync.RWMutex
}

func NewFeatureFlagRepository() *Repository {
	return &Repository{}
}

// projectStore representa o layout do arquivo: project -> flagName -> Entity.
type projectStore map[string]map[string]Entity

func (fr *Repository) readStore() (projectStore, error) {
	b, err := os.ReadFile(env.FilePath)
	if err != nil {
		if os.IsNotExist(err) {
			return projectStore{}, nil
		}
		return nil, err
	}

	if len(b) == 0 {
		return projectStore{}, nil
	}

	var store projectStore
	if err := json.Unmarshal(b, &store); err != nil {
		return nil, err
	}

	if store == nil {
		store = projectStore{}
	}

	return store, nil
}

func (fr *Repository) writeStore(store projectStore) error {
	b, err := json.Marshal(store)
	if err != nil {
		return err
	}

	return jsonfile.Write(env.FilePath, b)
}

func (fr *Repository) SaveFF(ctx context.Context, project string, input Entity) error {
	fr.mu.Lock()
	defer fr.mu.Unlock()

	store, err := fr.readStore()
	if err != nil {
		return err
	}

	if store[project] == nil {
		store[project] = map[string]Entity{}
	}

	input.Version = input.Version.Normalize()
	store[project][input.FlagName] = input

	return fr.writeStore(store)
}

func (fr *Repository) CreateFF(ctx context.Context, project string, input Entity) error {
	fr.mu.Lock()
	defer fr.mu.Unlock()

	store, err := fr.readStore()
	if err != nil {
		return err
	}

	if store[project] == nil {
		store[project] = map[string]Entity{}
	}
	if _, exists := store[project][input.FlagName]; exists {
		return ErrFlagExists
	}

	input.Version = input.Version.Normalize()
	store[project][input.FlagName] = input
	return fr.writeStore(store)
}

func (fr *Repository) SaveFFIfVersion(ctx context.Context, project string, input Entity, expectedVersion Version) error {
	fr.mu.Lock()
	defer fr.mu.Unlock()

	store, err := fr.readStore()
	if err != nil {
		return err
	}

	flags, ok := store[project]
	if !ok {
		return errorutils.NewNotFoundError("featureflag")
	}

	current, ok := flags[input.FlagName]
	if !ok {
		return errorutils.NewNotFoundError("featureflag")
	}

	if current.Version.Normalize() != expectedVersion.Normalize() {
		return ErrVersionMismatch
	}

	input.Version = input.Version.Normalize()
	store[project][input.FlagName] = input
	return fr.writeStore(store)
}

func (fr *Repository) GetFF(ctx context.Context, project, key string) (Entity, error) {
	fr.mu.RLock()
	defer fr.mu.RUnlock()

	store, err := fr.readStore()
	if err != nil {
		return Entity{}, err
	}

	flags, ok := store[project]
	if !ok {
		return Entity{}, errorutils.NewNotFoundError("featureflag")
	}

	if output, ok := flags[key]; ok {
		output.Version = output.Version.Normalize()
		return output, nil
	}

	return Entity{}, errorutils.NewNotFoundError("featureflag")
}

func (fr *Repository) GetAllFF(ctx context.Context, project string) (map[string]Entity, error) {
	fr.mu.RLock()
	defer fr.mu.RUnlock()

	store, err := fr.readStore()
	if err != nil {
		return map[string]Entity{}, err
	}

	if flags, ok := store[project]; ok {
		normalized := make(map[string]Entity, len(flags))
		for name, entity := range flags {
			entity.Version = entity.Version.Normalize()
			normalized[name] = entity
		}
		return normalized, nil
	}

	return map[string]Entity{}, nil
}

func (fr *Repository) ListProjects(ctx context.Context) ([]string, error) {
	fr.mu.RLock()
	defer fr.mu.RUnlock()

	store, err := fr.readStore()
	if err != nil {
		return nil, err
	}

	projects := make([]string, 0, len(store))
	for project := range store {
		projects = append(projects, project)
	}

	sort.Strings(projects)

	return projects, nil
}

func (fr *Repository) DeleteFFIfVersion(ctx context.Context, project, key string, expectedVersion Version) error {
	fr.mu.Lock()
	defer fr.mu.Unlock()

	store, err := fr.readStore()
	if err != nil {
		return err
	}

	flags, ok := store[project]
	if !ok {
		return errorutils.NewNotFoundError("featureflag")
	}

	current, ok := flags[key]
	if !ok {
		return errorutils.NewNotFoundError("featureflag")
	}

	if current.Version.Normalize() != expectedVersion.Normalize() {
		return ErrVersionMismatch
	}

	delete(flags, key)
	return fr.writeStore(store)
}

func (fr *Repository) DeleteFF(ctx context.Context, project, key string) error {
	fr.mu.Lock()
	defer fr.mu.Unlock()

	store, err := fr.readStore()
	if err != nil {
		return err
	}

	if flags, ok := store[project]; ok {
		delete(flags, key)
	}

	return fr.writeStore(store)
}
