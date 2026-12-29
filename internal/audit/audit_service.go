package audit

import (
	"context"
	"encoding/json"
	"time"

	"github.com/caramelotech/flaguinho/internal/ctxutils"
	"github.com/google/uuid"
)

// Service grava alterações na trilha de auditoria para um domínio fixo
// (ex.: "feature_flag" ou "content_hub"), definido na construção.
type Service struct {
	repo   Adapter
	domain string
}

func NewAuditService(repo Adapter, domain string) *Service {
	return &Service{repo: repo, domain: domain}
}

func (s Service) RecordChange(ctx context.Context, action, project, entityKey string, before, after json.RawMessage) error {
	emailValue, _ := ctxutils.GetValueCtx(ctx, ctxutils.EMAIL_KEY).(string)

	return s.repo.Record(ctx, Entity{
		ID:        uuid.New(),
		Email:     emailValue,
		Action:    action,
		Domain:    s.domain,
		Project:   project,
		EntityKey: entityKey,
		CreatedAt: time.Now(),
		Before:    before,
		After:     after,
	})
}

func (s Service) History(ctx context.Context, project, entityKey string, page, limit int) (HistoryPage, error) {
	stored, total, err := s.repo.History(ctx, s.domain, project, entityKey, page, limit)
	if err != nil {
		return HistoryPage{}, err
	}

	totalPages := 0
	if total > 0 {
		totalPages = (total + limit - 1) / limit
	}

	entries := make([]HistoryEntry, 0)
	if page <= totalPages {
		entries = make([]HistoryEntry, 0, len(stored))
		for _, entry := range stored {
			entries = append(entries, HistoryEntry{
				Email:     entry.Email,
				Action:    entry.Action,
				CreatedAt: entry.CreatedAt,
				Before:    entry.Before,
				After:     entry.After,
			})
		}
	}

	return HistoryPage{Entries: entries, Page: page, Limit: limit, TotalPages: totalPages}, nil
}
