package flagmetrics

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/caramelotech/flaguinho/internal/errorutils"
	"github.com/caramelotech/flaguinho/internal/featureflag"
)

const (
	defaultWindow    = 24 * time.Hour
	maxWindow        = 48 * time.Hour
	stepFiveMinutes  = "5m"
	stepOneHour      = "1h"
	invalidQueryBody = "invalid histogram query"
	metricsDisabled  = "metrics_disabled"
	storeUnavailable = "metrics store unavailable"
	histogramTimeFmt = time.RFC3339
)

type histogramResponse struct {
	FlagName string            `json:"flagName"`
	Project  string            `json:"project"`
	From     string            `json:"from"`
	To       string            `json:"to"`
	Step     string            `json:"step"`
	Buckets  []histogramBucket `json:"buckets"`
}

type histogramBucket struct {
	At    string `json:"at"`
	True  int    `json:"true"`
	False int    `json:"false"`
	Total int    `json:"total"`
}

func (h *Handler) histogram(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	if h.store == nil {
		http.Error(w, metricsDisabled, http.StatusNotFound)
		return
	}

	project := r.PathValue("project")
	if err := featureflag.ValidateProject(project); err != nil {
		errorutils.WriteHTTP(w, r, errorutils.NewValidationError(err.Error()))
		return
	}

	flag := r.PathValue("flag")
	if flag == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	from, to, stepName, step, ok := parseHistogramQuery(r, time.Now())
	if !ok {
		http.Error(w, invalidQueryBody, http.StatusBadRequest)
		return
	}

	if _, err := h.flags.GetFF(ctx, project, flag); err != nil {
		var notFound *errorutils.NotFoundError
		if errors.As(err, &notFound) {
			http.Error(w, notFound.Error(), http.StatusNotFound)
			return
		}
		errorutils.WriteHTTP(w, r, err)
		return
	}

	got, err := h.store.Histogram(ctx, project, flag, from, to, step)
	if err != nil {
		http.Error(w, storeUnavailable, http.StatusServiceUnavailable)
		return
	}

	payload := histogramResponse{
		FlagName: flag,
		Project:  project,
		From:     from.UTC().Format(histogramTimeFmt),
		To:       to.UTC().Format(histogramTimeFmt),
		Step:     stepName,
		Buckets:  fillEmptyBuckets(from, to, step, got),
	}

	output, err := json.Marshal(payload)
	if err != nil {
		errorutils.WriteHTTP(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(output)
}

func parseHistogramQuery(r *http.Request, now time.Time) (from, to time.Time, stepName string, step time.Duration, ok bool) {
	query := r.URL.Query()
	fromRaw, fromPresent := query["from"]
	toRaw, toPresent := query["to"]
	fromSet := fromPresent && len(fromRaw) > 0 && fromRaw[0] != ""
	toSet := toPresent && len(toRaw) > 0 && toRaw[0] != ""

	switch {
	case !fromSet && !toSet:
		to = now.UTC()
		from = to.Add(-defaultWindow)
	case fromSet && toSet:
		parsedFrom, errFrom := time.Parse(time.RFC3339, fromRaw[0])
		parsedTo, errTo := time.Parse(time.RFC3339, toRaw[0])
		if errFrom != nil || errTo != nil {
			return time.Time{}, time.Time{}, "", 0, false
		}
		from = parsedFrom.UTC()
		to = parsedTo.UTC()
	default:
		return time.Time{}, time.Time{}, "", 0, false
	}

	if !from.Before(to) || to.Sub(from) > maxWindow {
		return time.Time{}, time.Time{}, "", 0, false
	}

	stepName = query.Get("step")
	if stepName == "" {
		stepName = stepOneHour
	}
	switch stepName {
	case stepFiveMinutes:
		step = 5 * time.Minute
	case stepOneHour:
		step = time.Hour
	default:
		return time.Time{}, time.Time{}, "", 0, false
	}

	return from, to, stepName, step, true
}

func alignBucket(at time.Time, step time.Duration) time.Time {
	return at.UTC().Truncate(step)
}

func fillEmptyBuckets(from, to time.Time, step time.Duration, got []Bucket) []histogramBucket {
	counts := make(map[int64]Bucket, len(got))
	for _, bucket := range got {
		key := alignBucket(bucket.At, step).UnixNano()
		current := counts[key]
		current.True += bucket.True
		current.False += bucket.False
		current.Total += bucket.Total
		counts[key] = current
	}

	buckets := make([]histogramBucket, 0)
	for at := alignBucket(from, step); at.Before(to); at = at.Add(step) {
		bucket := counts[at.UnixNano()]
		buckets = append(buckets, histogramBucket{
			At:    at.Format(histogramTimeFmt),
			True:  bucket.True,
			False: bucket.False,
			Total: bucket.Total,
		})
	}
	return buckets
}
