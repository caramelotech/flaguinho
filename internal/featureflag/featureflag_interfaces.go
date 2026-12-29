package featureflag

import (
	"context"
	"encoding/json"

	"github.com/caramelotech/flaguinho/internal/audit"
	"github.com/google/uuid"
)

type Adapter interface {
	SaveFF(ctx context.Context, project string, input Entity) error
	CreateFF(ctx context.Context, project string, input Entity) error
	// SaveFFIfVersion só grava se o registro atual ainda tem input.ID e expectedVersion.
	SaveFFIfVersion(ctx context.Context, project string, input Entity, expectedVersion Version) error
	DeleteFFIfVersion(ctx context.Context, project, key string, flagID uuid.UUID, expectedVersion Version) error
	GetAllFF(ctx context.Context, project string) (map[string]Entity, error)
	GetFF(ctx context.Context, project, key string) (Entity, error)
	DeleteFF(ctx context.Context, project, key string) error
	ListProjects(ctx context.Context) ([]string, error)
}

// Auditor grava uma alteração de negócio na trilha de auditoria (email é lido
// do contexto pelo próprio implementador). Satisfeita por *audit.Service.
type Auditor interface {
	RecordChange(ctx context.Context, action, project, entityKey string, before, after json.RawMessage) error
	History(ctx context.Context, project, entityKey string, page, limit int) (audit.HistoryPage, error)
}
