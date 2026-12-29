package audit

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

const (
	ActionCreated = "created"
	ActionUpdated = "updated"
	ActionDeleted = "deleted"
)

type Entity struct {
	ID        uuid.UUID       `json:"id" bson:"id"`
	Email     string          `json:"email" bson:"email"`
	Action    string          `json:"action" bson:"action"`
	Domain    string          `json:"domain" bson:"domain"`
	Project   string          `json:"project" bson:"project"`
	EntityKey string          `json:"entity_key" bson:"entity_key"`
	CreatedAt time.Time       `json:"created_at" bson:"created_at"`
	Before    json.RawMessage `json:"before" bson:"before"`
	After     json.RawMessage `json:"after" bson:"after"`
}

// HistoryEntry é o que a consulta devolve. O id, o domínio, o project e a
// chave ficam de fora.
type HistoryEntry struct {
	Email     string          `json:"email"`
	Action    string          `json:"action"`
	CreatedAt time.Time       `json:"created_at"`
	Before    json.RawMessage `json:"before"`
	After     json.RawMessage `json:"after"`
}

type HistoryPage struct {
	Entries    []HistoryEntry `json:"entries"`
	Page       int            `json:"page"`
	Limit      int            `json:"limit"`
	TotalPages int            `json:"total_pages"`
}
