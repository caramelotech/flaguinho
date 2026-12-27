package flagmetrics

import (
	"context"
	"time"
)

// Event é uma leitura de flag já validada, pronta para o merge.
type Event struct {
	EventID  string
	FlagName string
	Type     string
	EventAt  time.Time
	Value    bool
}

// MergeResult resume o que o store fez com o lote.
type MergeResult struct {
	Accepted   int
	Duplicates int
	Discarded  int
}

// Bucket é um intervalo do histograma. O store devolve só buckets com
// evento; o handler completa os vazios com zero.
type Bucket struct {
	At    time.Time
	True  int
	False int
	Total int
}

// Store persiste leituras de flag. Um Store nulo no handler significa
// métricas desligadas.
type Store interface {
	Merge(ctx context.Context, project string, events []Event) (MergeResult, error)
	Histogram(ctx context.Context, project, flagName string, from, to time.Time, step time.Duration) ([]Bucket, error)
	Ready(ctx context.Context) error
}
