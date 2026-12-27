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

// Store persiste leituras de flag. A spec 005 só precisa de Merge.
// A implementação MongoDB, Histogram e Ready ficam na spec 004.
type Store interface {
	Merge(ctx context.Context, project string, events []Event) (MergeResult, error)
}
