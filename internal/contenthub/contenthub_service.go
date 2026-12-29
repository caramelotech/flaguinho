package contenthub

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/caramelotech/flaguinho/internal/audit"
	"github.com/caramelotech/flaguinho/internal/ctxlog"
	"github.com/caramelotech/flaguinho/internal/errorutils"
)

const (
	actionCreated = "created"
	actionUpdated = "updated"
	actionDeleted = "deleted"
)

type Service struct {
	repository Adapter
	auditor    Auditor
}

func NewContentHubService(repository Adapter, auditor Auditor) *Service {
	return &Service{repository: repository, auditor: auditor}
}

func (ch Service) CreateOrUpdate(ctx context.Context, contenthub Entity) error {
	data, err := ch.repository.GetContentHub(ctx, contenthub.Variable)

	if err != nil {
		switch err.(type) {
		case *errorutils.NotFoundError:
			if err := ch.repository.SaveContentHub(ctx, contenthub); err != nil {
				return err
			}
			ch.recordChange(ctx, actionCreated, contenthub.Variable, nil, FromDomain(contenthub))
			return nil
		default:
			return err
		}
	}

	contenthub.ID = data.ID
	contenthub.CreatedAt = data.CreatedAt

	if err := ch.repository.SaveContentHub(ctx, contenthub); err != nil {
		return fmt.Errorf("error on save contenthub: %w", err)
	}

	ch.recordChange(ctx, actionUpdated, contenthub.Variable, FromDomain(data), FromDomain(contenthub))
	return nil
}

func (ch Service) RemoveContentHub(ctx context.Context, key string) error {
	current, err := ch.repository.GetContentHub(ctx, key)
	found := err == nil
	if err != nil {
		var notFound *errorutils.NotFoundError
		if !errors.As(err, &notFound) {
			return err
		}
	}

	if err := ch.repository.DeleteContentHub(ctx, key); err != nil {
		return err
	}

	var before any
	if found {
		before = FromDomain(current)
	}
	ch.recordChange(ctx, actionDeleted, key, before, nil)
	return nil
}

// recordChange grava a auditoria de forma best-effort: uma falha aqui não
// reverte a escrita principal nem falha a requisição do usuário, só é logada.
// project vem sempre vazio — content hub não tem essa dimensão (spec 001 §9).
// O instantâneo é montado antes da chamada; falha ao montar o JSON também só
// é logada.
func (ch Service) recordChange(ctx context.Context, action, entityKey string, before, after any) {
	beforeJSON, beforeErr := snapshotJSON(before)
	afterJSON, afterErr := snapshotJSON(after)
	if beforeErr != nil || afterErr != nil {
		err := beforeErr
		if err == nil {
			err = afterErr
		}
		ctxlog.GetLogger(ctx).Error("failed to record audit trail", "error", err, "action", action, "entity_key", entityKey)
		return
	}

	if err := ch.auditor.RecordChange(ctx, action, "", entityKey, beforeJSON, afterJSON); err != nil {
		ctxlog.GetLogger(ctx).Error("failed to record audit trail", "error", err, "action", action, "entity_key", entityKey)
	}
}

func snapshotJSON(value any) (json.RawMessage, error) {
	if value == nil {
		return nil, nil
	}
	return json.Marshal(value)
}

func (ch Service) History(ctx context.Context, key string, page, limit int) (audit.HistoryPage, error) {
	return ch.auditor.History(ctx, "", key, page, limit)
}

func (ch Service) GetAllContentHub(ctx context.Context) (map[string]Entity, error) {
	return ch.repository.GetAllContentHub(ctx)
}

func (ch Service) GetContentHub(ctx context.Context, key string) (Entity, error) {
	contenthub, err := ch.repository.GetContentHub(ctx, key)
	if err != nil {
		return contenthub, err
	}

	return contenthub, nil
}
