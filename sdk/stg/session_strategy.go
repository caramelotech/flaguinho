package stg

import (
	"errors"
)

type SessionStrategy struct {
	SessionID string `json:"session_id" bson:"session_id"`
	Response  any    `json:"response" bson:"response"`
}

type SessionsStrategies []SessionStrategy

var ErrInvalidSessionStrategy = errors.New("required default session strategy")

func (bs *SessionsStrategies) Validate() error {
	for _, strategy := range *bs {
		if strategy.SessionID == "default" {
			return nil
		}
	}
	return ErrInvalidSessionStrategy
}

func (bs SessionsStrategies) Val(sessionID string) any {
	var found bool
	var defaultResponse any
	var result any
	for _, strategy := range bs {
		if strategy.SessionID == sessionID {
			found = true
			result = strategy.Response
			break
		}
		if strategy.SessionID == "default" {
			defaultResponse = strategy.Response
		}
	}

	if !found {
		return defaultResponse
	}

	return result
}
