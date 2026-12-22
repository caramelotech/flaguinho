package strategy

import "github.com/caramelotech/flaguinho/sdk/stg"

// Strategy é a mesma do SDK, para servidor e clientes nunca divergirem na avaliação.
type Strategy = stg.Strategy[bool]
