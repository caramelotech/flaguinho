package flagmetrics

import (
	"encoding/json"
	"net/http"

	"github.com/caramelotech/flaguinho/internal/errorutils"
	"github.com/caramelotech/flaguinho/internal/featureflag"
)

func (h *Handler) status(w http.ResponseWriter, r *http.Request) {
	if h.store == nil {
		writeMetricsDisabled(w)
		return
	}

	project := r.PathValue("project")
	if err := featureflag.ValidateProject(project); err != nil {
		errorutils.WriteHTTP(w, r, errorutils.NewValidationError(err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]bool{"enabled": true})
}
