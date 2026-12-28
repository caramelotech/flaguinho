package featureflag

import (
	"errors"
	"strings"
	"time"

	"github.com/caramelotech/flaguinho/internal/strategy"
	"github.com/google/uuid"
)

type Dto struct {
	ID         uuid.UUID             `json:"id"`
	Project    string                `json:"project"`
	FlagName   string                `json:"flag_name"`
	Active     bool                  `json:"active"`
	Strategies *strategy.StrategyDto `json:"strategy,omitempty"`
	Version    int                   `json:"version"`
}

func ToDomain(project string, input Dto) (Entity, error) {
	if err := ValidateProject(project); err != nil {
		return Entity{}, err
	}

	if strings.TrimSpace(input.FlagName) == "" {
		return Entity{}, errors.New("flag name is required")
	}

	var strategies strategy.Strategy
	if input.Strategies != nil {
		var err error
		if strategies, err = input.Strategies.ToDomain(); err != nil {
			return Entity{}, err
		}
	}

	return Entity{
		ID:         input.ID,
		Project:    project,
		FlagName:   input.FlagName,
		Strategies: strategies,
		Active:     input.Active,
		CreatedAt:  time.Now(),
		Version:    Version(input.Version),
	}, nil
}

func DtoFromDomain(ff Entity) Dto {
	strategies := strategy.StrategyFromDomain(ff.Strategies)
	return Dto{
		ID:         ff.ID,
		Project:    ff.Project,
		FlagName:   ff.FlagName,
		Active:     ff.Active,
		Strategies: &strategies,
		Version:    int(ff.Version),
	}
}
