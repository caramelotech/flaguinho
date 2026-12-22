package featureflag

import "github.com/caramelotech/flaguinho/sdk/stg"

type Flag struct {
	Active   bool
	FlagName string             `json:"flag_name"`
	Strategy stg.Strategy[bool] `json:"strategy"`
}

// An inactive flag is off for everyone: the strategy only narrows an active flag.
func (ff Flag) IsUseStrategy() bool {
	return ff.Active && ff.Strategy.WithStrategy
}

func (ff Flag) Increment() Flag {
	ff.Strategy.SetQtdCall()
	return ff
}

func (ff Flag) ValidateStrategy(sessionID string) Flag {
	ff.Active = ff.Strategy.StrategyBool(ff.FlagName, sessionID)
	return ff
}

func (ff Flag) Balancer() Flag {
	ff.Active = ff.Strategy.Balancer(ff.FlagName)
	return ff
}

func (ff Flag) Bool() bool {
	return ff.Active
}
