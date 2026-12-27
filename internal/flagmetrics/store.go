package flagmetrics

import (
	"context"
	"time"
)

// Bucket é um intervalo do histograma. A spec 004 devolve só buckets com
// evento; o handler completa os vazios com zero.
type Bucket struct {
	At    time.Time
	True  int
	False int
	Total int
}

// Store é o recorte de persistência que o histograma precisa. Merge e Ready
// entram com a spec 004.
type Store interface {
	Histogram(ctx context.Context, project, flagName string, from, to time.Time, step time.Duration) ([]Bucket, error)
}
