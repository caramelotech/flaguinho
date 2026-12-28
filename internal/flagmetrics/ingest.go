package flagmetrics

import (
	"errors"
	"net/http"
	"time"

	"github.com/caramelotech/flaguinho/internal/ctxlog"
	"github.com/caramelotech/flaguinho/internal/errorutils"
	"github.com/caramelotech/flaguinho/internal/featureflag"
)

const metricsWindow = 24 * time.Hour

type ingestPayload struct {
	Events []ingestEvent `json:"events"`
}

type ingestEvent struct {
	EventID  string `json:"eventId"`
	FlagName string `json:"flagName"`
	Type     string `json:"type"`
	EventAt  string `json:"eventAt"`
	Value    bool   `json:"value"`
}

func (h *Handler) ingest(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	if h.store == nil {
		writeMetricsDisabled(w)
		return
	}

	project := r.PathValue("project")
	if err := featureflag.ValidateProject(project); err != nil {
		errorutils.WriteHTTP(w, r, errorutils.NewValidationError(err.Error()))
		return
	}

	var payload ingestPayload
	if err := errorutils.DecodeJSON(r, &payload); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			ctxlog.GetLogger(r.Context()).Warn("metrics ingest body too large",
				"project", project,
				"content_length", r.ContentLength,
				"limit", tooLarge.Limit,
			)
		}
		errorutils.WriteHTTP(w, r, err)
		return
	}

	now := time.Now()
	valid := make([]Event, 0, len(payload.Events))
	seen := make(map[string]struct{}, len(payload.Events))
	for _, raw := range payload.Events {
		event, reason := parseEvent(raw, now)
		if reason != "" {
			ctxlog.GetLogger(r.Context()).Warn("discarded metric event",
				"project", project,
				"eventId", raw.EventID,
				"reason", reason,
			)
			continue
		}
		if _, duplicate := seen[event.EventID]; duplicate {
			continue
		}
		seen[event.EventID] = struct{}{}
		valid = append(valid, event)
	}

	if _, err := h.store.Merge(r.Context(), project, valid); err != nil {
		ctxlog.GetLogger(r.Context()).Error("metrics store unavailable",
			"project", project,
			"error", err,
		)
		http.Error(w, "metrics store unavailable", http.StatusServiceUnavailable)
		return
	}

	w.WriteHeader(http.StatusAccepted)
}

func parseEvent(raw ingestEvent, now time.Time) (Event, string) {
	if raw.EventID == "" {
		return Event{}, "empty eventId"
	}
	if raw.FlagName == "" {
		return Event{}, "empty flagName"
	}
	if raw.Type == "" {
		return Event{}, "empty type"
	}
	if raw.Type != "read" {
		return Event{}, "type is not read"
	}
	if raw.EventAt == "" {
		return Event{}, "empty eventAt"
	}

	eventAt, err := time.Parse(time.RFC3339Nano, raw.EventAt)
	if err != nil {
		return Event{}, "eventAt is not RFC 3339"
	}
	if eventAt.Before(now.Add(-metricsWindow)) || eventAt.After(now.Add(metricsWindow)) {
		return Event{}, "eventAt outside 24h window"
	}

	return Event{
		EventID:  raw.EventID,
		FlagName: raw.FlagName,
		Type:     raw.Type,
		EventAt:  eventAt,
		Value:    raw.Value,
	}, ""
}
