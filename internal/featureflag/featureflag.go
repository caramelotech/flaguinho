package featureflag

import (
	"errors"
	"time"

	"github.com/caramelotech/flaguinho/internal/strategy"

	"github.com/google/uuid"
)

// ErrVersionMismatch indica que o id ou a version persistida já não é a esperada.
var ErrVersionMismatch = errors.New("feature flag version mismatch")

// ErrFlagExists indica que a criação encontrou a flag já gravada.
var ErrFlagExists = errors.New("feature flag already exists")

type Version int

func (v Version) Normalize() Version {
	if v == 0 {
		return 1
	}
	return v
}

type Entity struct {
	ID         uuid.UUID         `json:"id" bson:"id"`
	Project    string            `json:"project" bson:"project"`
	FlagName   string            `json:"flag_name" bson:"flag_name"`
	Strategies strategy.Strategy `json:"strategy" bson:"strategy"`
	Active     bool              `json:"active" bson:"active"`
	CreatedAt  time.Time         `json:"created_at" bson:"created_at"`
	Version    Version           `json:"version" bson:"version"`
}

// VersionConflictError carrega o registro atual quando a atualização parte de
// um id ou de uma version que já não é a persistida.
type VersionConflictError struct {
	Current Entity
}

func (e *VersionConflictError) Error() string {
	return "feature flag version conflict"
}

func (ff Entity) SetStrategy(sessionID string) Entity {
	ff.Active = ff.Strategies.StrategyBool(ff.FlagName, sessionID)
	return ff
}

func (ff Entity) SetQtdCall() Entity {
	ff.Strategies.SetQtdCall()
	return ff
}

// An inactive flag is off for everyone: the strategy only narrows an active flag.
func (ff Entity) IsUseStrategy() bool {
	return ff.Active && ff.Strategies.WithStrategy
}
