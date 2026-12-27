package flagmetrics

import (
	"context"
	"time"
)

type Event struct {
	EventID  string
	FlagName string
	Type     string
	EventAt  time.Time
	Value    bool
}

type MergeResult struct {
	Accepted   int
	Duplicates int
	Discarded  int
}

type Bucket struct {
	At    time.Time
	True  int
	False int
	Total int
}

type Store interface {
	Merge(ctx context.Context, project string, events []Event) (MergeResult, error)
	Histogram(ctx context.Context, project, flagName string, from, to time.Time, step time.Duration) ([]Bucket, error)
	Ready(ctx context.Context) error
}
