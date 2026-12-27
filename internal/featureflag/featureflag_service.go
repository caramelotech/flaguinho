package featureflag

import (
	"context"
	"errors"
	"fmt"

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

func NewFeatureflagService(repository Adapter, auditor Auditor) *Service {
	return &Service{repository: repository, auditor: auditor}
}

func (ff Service) CreateOrUpdate(ctx context.Context, project string, featureflag Entity, keepStrategy bool, force bool) (Entity, error) {
	current, err := ff.repository.GetFF(ctx, project, featureflag.FlagName)
	if err == nil {
		return ff.update(ctx, project, current, featureflag, keepStrategy, force)
	}

	var notFound *errorutils.NotFoundError
	if !errors.As(err, &notFound) {
		return Entity{}, err
	}

	saved, err := ff.create(ctx, project, featureflag)
	if err == nil {
		return saved, nil
	}
	if !errors.Is(err, ErrFlagExists) {
		return Entity{}, err
	}

	current, err = ff.repository.GetFF(ctx, project, featureflag.FlagName)
	if err != nil {
		return Entity{}, err
	}
	return ff.update(ctx, project, current, featureflag, keepStrategy, force)
}

func (ff Service) create(ctx context.Context, project string, featureflag Entity) (Entity, error) {
	featureflag.Version = 1
	if err := ff.repository.CreateFF(ctx, project, featureflag); err != nil {
		return Entity{}, err
	}

	ff.recordChange(ctx, actionCreated, project, featureflag.FlagName)
	return featureflag, nil
}

func (ff Service) update(ctx context.Context, project string, current, incoming Entity, keepStrategy bool, force bool) (Entity, error) {
	current.Version = current.Version.Normalize()
	if staleVersion(force, incoming.Version, current.Version) {
		return current, &VersionConflictError{Current: current}
	}

	updated := applyUpdate(current, incoming, keepStrategy)
	if err := ff.saveUpdated(ctx, project, updated, current.Version, force); err != nil {
		return ff.conflictOrSaveError(ctx, project, updated.FlagName, force, err)
	}

	ff.recordChange(ctx, actionUpdated, project, updated.FlagName)
	return updated, nil
}

func staleVersion(force bool, incoming, current Version) bool {
	if force {
		return false
	}
	return incoming == 0 || incoming != current
}

func applyUpdate(current, incoming Entity, keepStrategy bool) Entity {
	current.Active = incoming.Active
	if !keepStrategy {
		current.Strategies = incoming.Strategies
	}
	current.Version = current.Version + 1
	return current
}

func (ff Service) saveUpdated(ctx context.Context, project string, updated Entity, expected Version, force bool) error {
	if force {
		if err := ff.repository.SaveFF(ctx, project, updated); err != nil {
			return fmt.Errorf("error on save in repository: %w", err)
		}
		return nil
	}

	if err := ff.repository.SaveFFIfVersion(ctx, project, updated, expected); err != nil {
		if errors.Is(err, ErrVersionMismatch) {
			return err
		}
		return fmt.Errorf("error on save in repository: %w", err)
	}
	return nil
}

func (ff Service) conflictOrSaveError(ctx context.Context, project, flagName string, force bool, err error) (Entity, error) {
	if force || !errors.Is(err, ErrVersionMismatch) {
		return Entity{}, err
	}

	current, getErr := ff.repository.GetFF(ctx, project, flagName)
	if getErr != nil {
		return Entity{}, getErr
	}

	current.Version = current.Version.Normalize()
	return current, &VersionConflictError{Current: current}
}

func (ff Service) RemoveFeatureFlag(ctx context.Context, project, key string, version Version, force bool) error {
	current, err := ff.repository.GetFF(ctx, project, key)
	if err != nil {
		var notFound *errorutils.NotFoundError
		if errors.As(err, &notFound) {
			return ff.repository.DeleteFF(ctx, project, key)
		}
		return err
	}

	current.Version = current.Version.Normalize()
	if staleVersion(force, version, current.Version) {
		return &VersionConflictError{Current: current}
	}

	if err := ff.deleteCurrent(ctx, project, key, current.Version, force); err != nil {
		return ff.conflictOrDeleteError(ctx, project, key, force, err)
	}

	ff.recordChange(ctx, actionDeleted, project, key)
	return nil
}

func (ff Service) deleteCurrent(ctx context.Context, project, key string, expected Version, force bool) error {
	if force {
		return ff.repository.DeleteFF(ctx, project, key)
	}
	return ff.repository.DeleteFFIfVersion(ctx, project, key, expected)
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
func (ff Service) recordChange(ctx context.Context, action, project, entityKey string) {
	if err := ff.auditor.RecordChange(ctx, action, project, entityKey); err != nil {
		ctxlog.GetLogger(ctx).Error("failed to record audit trail", "error", err, "action", action, "project", project, "entity_key", entityKey)
	}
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
