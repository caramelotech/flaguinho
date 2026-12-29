package featureflag

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/caramelotech/flaguinho/internal/audit"
	"github.com/caramelotech/flaguinho/internal/ctxlog"
	"github.com/caramelotech/flaguinho/internal/errorutils"
	"github.com/google/uuid"
)

const (
	actionCreated = "created"
	actionUpdated = "updated"
	actionDeleted = "deleted"
)

// maxSaveAttempts impede que uma flag muito disputada prenda a requisição.
const maxSaveAttempts = 3

type Service struct {
	repository Adapter
	auditor    Auditor
}

func NewFeatureflagService(repository Adapter, auditor Auditor) *Service {
	return &Service{repository: repository, auditor: auditor}
}

// CreateOrUpdate relê e tenta de novo quando outra escrita entra entre a leitura
// e a gravação. Sem force, a releitura recusa a edição que ficou velha.
func (ff Service) CreateOrUpdate(ctx context.Context, project string, incoming Entity, keepStrategy bool, force bool) (Entity, error) {
	for range maxSaveAttempts {
		saved, err := ff.tryCreateOrUpdate(ctx, project, incoming, keepStrategy, force)
		if errors.Is(err, ErrVersionMismatch) || errors.Is(err, ErrFlagExists) {
			continue
		}
		return saved, err
	}
	return Entity{}, fmt.Errorf("feature flag %q kept changing during the save", incoming.FlagName)
}

func (ff Service) tryCreateOrUpdate(ctx context.Context, project string, incoming Entity, keepStrategy bool, force bool) (Entity, error) {
	current, err := ff.repository.GetFF(ctx, project, incoming.FlagName)
	if err == nil {
		return ff.update(ctx, project, current, incoming, keepStrategy, force)
	}

	var notFound *errorutils.NotFoundError
	if !errors.As(err, &notFound) {
		return Entity{}, err
	}

	// id ou version no body mostram que a intenção era atualizar: a flag foi
	// apagada depois da leitura e não pode voltar por uma edição.
	if !force && (incoming.ID != uuid.Nil || incoming.Version != 0) {
		return Entity{}, err
	}
	return ff.create(ctx, project, incoming)
}

func (ff Service) create(ctx context.Context, project string, featureflag Entity) (Entity, error) {
	featureflag.ID = uuid.New()
	featureflag.Version = 1
	if err := ff.repository.CreateFF(ctx, project, featureflag); err != nil {
		return Entity{}, err
	}

	ff.recordChange(ctx, actionCreated, project, featureflag.FlagName, nil, featureflag)
	return featureflag, nil
}

func (ff Service) update(ctx context.Context, project string, current, incoming Entity, keepStrategy bool, force bool) (Entity, error) {
	current.Version = current.Version.Normalize()
	if !force && isStale(current, incoming.ID, incoming.Version) {
		return current, &VersionConflictError{Current: current}
	}

	updated := applyUpdate(current, incoming, keepStrategy)
	if err := ff.repository.SaveFFIfVersion(ctx, project, updated, current.Version); err != nil {
		return Entity{}, fmt.Errorf("error on save in repository: %w", err)
	}

	ff.recordChange(ctx, actionUpdated, project, updated.FlagName, current, updated)
	return updated, nil
}

// isStale compara também o id, porque uma flag apagada e recriada com o mesmo
// nome volta para a version 1.
func isStale(current Entity, flagID uuid.UUID, version Version) bool {
	return flagID != current.ID || version != current.Version
}

func applyUpdate(current, incoming Entity, keepStrategy bool) Entity {
	current.Active = incoming.Active
	if !keepStrategy {
		current.Strategies = incoming.Strategies
	}
	current.Version = current.Version + 1
	return current
}

func (ff Service) RemoveFeatureFlag(ctx context.Context, project, key string, flagID uuid.UUID, version Version, force bool) error {
	current, err := ff.repository.GetFF(ctx, project, key)
	if err != nil {
		var notFound *errorutils.NotFoundError
		if errors.As(err, &notFound) {
			return ff.repository.DeleteFF(ctx, project, key)
		}
		return err
	}

	current.Version = current.Version.Normalize()
	if !force && isStale(current, flagID, version) {
		return &VersionConflictError{Current: current}
	}

	if err := ff.deleteCurrent(ctx, project, key, current, force); err != nil {
		return ff.conflictOrDeleteError(ctx, project, key, force, err)
	}

	ff.recordChange(ctx, actionDeleted, project, key, current, nil)
	return nil
}

func (ff Service) deleteCurrent(ctx context.Context, project, key string, current Entity, force bool) error {
	if force {
		return ff.repository.DeleteFF(ctx, project, key)
	}
	return ff.repository.DeleteFFIfVersion(ctx, project, key, current.ID, current.Version)
}

func (ff Service) conflictOrDeleteError(ctx context.Context, project, key string, force bool, err error) error {
	if force || !errors.Is(err, ErrVersionMismatch) {
		return err
	}

	current, getErr := ff.repository.GetFF(ctx, project, key)
	if getErr != nil {
		return getErr
	}

	current.Version = current.Version.Normalize()
	return &VersionConflictError{Current: current}
}

// recordChange grava a auditoria de forma best-effort: uma falha aqui não
// reverte a escrita principal nem falha a requisição do usuário, só é logada.
// O instantâneo é montado antes da chamada; falha ao montar o JSON também só
// é logada.
func (ff Service) recordChange(ctx context.Context, action, project, entityKey string, before, after any) {
	beforeJSON, beforeErr := snapshotJSON(before)
	afterJSON, afterErr := snapshotJSON(after)
	if beforeErr != nil || afterErr != nil {
		err := beforeErr
		if err == nil {
			err = afterErr
		}
		ctxlog.GetLogger(ctx).Error("failed to record audit trail", "error", err, "action", action, "project", project, "entity_key", entityKey)
		return
	}

	if err := ff.auditor.RecordChange(ctx, action, project, entityKey, beforeJSON, afterJSON); err != nil {
		ctxlog.GetLogger(ctx).Error("failed to record audit trail", "error", err, "action", action, "project", project, "entity_key", entityKey)
	}
}

func snapshotJSON(value any) (json.RawMessage, error) {
	if value == nil {
		return nil, nil
	}
	return json.Marshal(value)
}

func (ff Service) History(ctx context.Context, project, key string, page, limit int) (audit.HistoryPage, error) {
	return ff.auditor.History(ctx, project, key, page, limit)
}

func (ff Service) GetAllFeatureFlag(ctx context.Context, project string) (map[string]Entity, error) {
	return ff.repository.GetAllFF(ctx, project)
}

func (ff Service) ListProjects(ctx context.Context) ([]string, error) {
	return ff.repository.ListProjects(ctx)
}

func (ff Service) GetFeatureFlag(ctx context.Context, project, key string, sessionID string) (Entity, error) {
	featureflag, err := ff.repository.GetFF(ctx, project, key)
	if err != nil {
		return Entity{}, err
	}

	if featureflag.IsUseStrategy() {
		return featureflag.SetStrategy(sessionID), nil
	}

	return featureflag, nil
}

func (ff Service) GetFeatureFlagBySDK(ctx context.Context, project, key string, sessionID string) (Entity, error) {
	featureflag, err := ff.repository.GetFF(ctx, project, key)
	if err != nil {
		return Entity{}, err
	}

	featureflag.Version = featureflag.Version.Normalize()

	if featureflag.IsUseStrategy() {
		return featureflag.SetStrategy(sessionID), nil
	}

	return featureflag, nil
}
