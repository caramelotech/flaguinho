package audit

import (
	"net/url"
	"strconv"

	"github.com/caramelotech/flaguinho/internal/errorutils"
)

const (
	defaultHistoryPage  = 1
	defaultHistoryLimit = 50
	maxHistoryLimit     = 200
)

// ParseHistoryQuery lê page e limit. Ausente usa o padrão. Valor que não é
// inteiro, page menor que 1 ou limit fora de 1 a 200 devolve invalid history query.
func ParseHistoryQuery(query url.Values) (page, limit int, err error) {
	page, err = historyInt(query.Get("page"), defaultHistoryPage)
	if err != nil || page < 1 {
		return 0, 0, errorutils.NewValidationError("invalid history query")
	}

	limit, err = historyInt(query.Get("limit"), defaultHistoryLimit)
	if err != nil || limit < 1 || limit > maxHistoryLimit {
		return 0, 0, errorutils.NewValidationError("invalid history query")
	}

	return page, limit, nil
}

func historyInt(raw string, fallback int) (int, error) {
	if raw == "" {
		return fallback, nil
	}
	return strconv.Atoi(raw)
}
