package featureflag

import (
	"context"
	"encoding/json"

	"github.com/caramelotech/flaguinho/internal/audit"
)

// noopAuditor satisfaz Auditor sem gravar nada — usado nos testes que não
// exercitam a trilha de auditoria diretamente.
type noopAuditor struct{}

func (noopAuditor) RecordChange(ctx context.Context, action, project, entityKey string, before, after json.RawMessage) error {
	return nil
}

func (noopAuditor) History(ctx context.Context, project, entityKey string, page, limit int) (audit.HistoryPage, error) {
	return audit.HistoryPage{Entries: []audit.HistoryEntry{}, Page: page, Limit: limit}, nil
}
