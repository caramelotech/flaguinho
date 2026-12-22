package stg

import (
	"errors"
	"testing"
)

func TestSessionsStrategies(t *testing.T) {
	withDefault := SessionsStrategies{{SessionID: "default", Response: "all"}, {SessionID: "vip", Response: "vip"}}
	withoutDefault := SessionsStrategies{{SessionID: "vip", Response: "vip"}}

	if err := withDefault.Validate(); err != nil {
		t.Errorf("Validate() with default = %v, want nil", err)
	}
	if err := withoutDefault.Validate(); !errors.Is(err, ErrInvalidSessionStrategy) {
		t.Errorf("Validate() without default = %v, want %v", err, ErrInvalidSessionStrategy)
	}

	if got := withDefault.Val("vip"); got != "vip" {
		t.Errorf("Val(vip) = %v, want vip", got)
	}
	if got := withDefault.Val("unknown"); got != "all" {
		t.Errorf("Val(unknown) = %v, want the default", got)
	}
	if got := withoutDefault.Val("unknown"); got != nil {
		t.Errorf("Val(unknown) without default = %v, want nil", got)
	}
}
