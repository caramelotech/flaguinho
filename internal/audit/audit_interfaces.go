package audit

import "context"

type Adapter interface {
	Record(ctx context.Context, entry Entity) error
	History(ctx context.Context, domain, project, entityKey string, page, limit int) (entries []Entity, total int, err error)
}
