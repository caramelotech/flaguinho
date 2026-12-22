package contenthub

import (
	"encoding/json"
	"time"

	"github.com/caramelotech/flaguinho/sdk/stg"
)

type Value []byte

type Content struct {
	Key              string                 `json:"key"`
	Description      string                 `json:"description"`
	CreatedAt        time.Time              `json:"created_at"`
	SessionStrategy  stg.SessionsStrategies `json:"session_strategy"`
	BalancerStrategy stg.BalancerStrategy   `json:"balancer_strategy"`
}

func (ff Content) Value() Value {
	value := ff.BalancerStrategy.Distribution()
	b, _ := json.Marshal(value)
	return b
}
