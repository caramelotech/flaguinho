package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/caramelotech/flaguinho/internal/mongodb"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/bsontype"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoDBRepository struct {
	collection *mongo.Collection
	timeout    time.Duration
}

const (
	collectionName      = mongodb.CollectionName("audit_log")
	createdAtIndexModel = mongodb.IndexModel("created_at")
)

func NewMongoDBAuditRepository(database *mongo.Database) (*MongoDBRepository, error) {
	collection := database.Collection(collectionName.String())

	// Índice não-único: uma trilha de auditoria não tem chave natural para
	// deduplicar, é sempre insert; o índice existe só para acelerar
	// consultas futuras por período.
	if err := mongodb.CreateIndex(collection, createdAtIndexModel); err != nil {
		return nil, fmt.Errorf("error on create index: %w", err)
	}

	if err := mongodb.CreateCompoundIndex(
		collection,
		mongodb.IndexModel(domain),
		mongodb.IndexModel(project),
		mongodb.IndexModel(entityKey),
		mongodb.IndexModel(createdAt),
	); err != nil {
		return nil, fmt.Errorf("error on create history index: %w", err)
	}

	return &MongoDBRepository{
		collection: collection,
		timeout:    10 * time.Second,
	}, nil
}

func (mr *MongoDBRepository) Record(ctx context.Context, entry Entity) error {
	ctx, cancel := context.WithTimeout(ctx, mr.timeout)
	defer cancel()

	doc := bson.M{
		id:        entry.ID,
		email:     entry.Email,
		action:    entry.Action,
		domain:    entry.Domain,
		project:   entry.Project,
		entityKey: entry.EntityKey,
		createdAt: entry.CreatedAt,
	}

	beforeDoc, err := snapshotDocument(entry.Before)
	if err != nil {
		return err
	}
	if beforeDoc != nil {
		doc[before] = beforeDoc
	}

	afterDoc, err := snapshotDocument(entry.After)
	if err != nil {
		return err
	}
	if afterDoc != nil {
		doc[after] = afterDoc
	}

	_, err = mr.collection.InsertOne(ctx, doc)
	return err
}

func (mr *MongoDBRepository) History(ctx context.Context, domainName, projectName, key string, page, limit int) ([]Entity, int, error) {
	ctx, cancel := context.WithTimeout(ctx, mr.timeout)
	defer cancel()

	filter := bson.M{
		domain:    domainName,
		project:   projectName,
		entityKey: key,
	}

	total, err := mr.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	opts := options.Find().
		SetSort(bson.D{{Key: createdAt, Value: -1}, {Key: id, Value: -1}}).
		SetSkip(int64((page - 1) * limit)).
		SetLimit(int64(limit))

	cursor, err := mr.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	entries := make([]Entity, 0)
	for cursor.Next(ctx) {
		var doc storedEntry
		if err := cursor.Decode(&doc); err != nil {
			return nil, 0, err
		}
		entry, err := doc.entity()
		if err != nil {
			return nil, 0, err
		}
		entries = append(entries, entry)
	}
	if err := cursor.Err(); err != nil {
		return nil, 0, err
	}

	return entries, int(total), nil
}

// snapshotDocument grava o instantâneo com os nomes JSON do contrato. nil e
// null ficam de fora do documento e a consulta devolve JSON null.
func snapshotDocument(raw json.RawMessage) (any, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}

	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, err
	}
	return value, nil
}

type storedEntry struct {
	ID        uuid.UUID     `bson:"id"`
	Email     string        `bson:"email"`
	Action    string        `bson:"action"`
	Domain    string        `bson:"domain"`
	Project   string        `bson:"project"`
	EntityKey string        `bson:"entity_key"`
	CreatedAt time.Time     `bson:"created_at"`
	Before    bson.RawValue `bson:"before"`
	After     bson.RawValue `bson:"after"`
}

func (doc storedEntry) entity() (Entity, error) {
	beforeRaw, err := snapshotRaw(doc.Before)
	if err != nil {
		return Entity{}, err
	}
	afterRaw, err := snapshotRaw(doc.After)
	if err != nil {
		return Entity{}, err
	}

	return Entity{
		ID:        doc.ID,
		Email:     doc.Email,
		Action:    doc.Action,
		Domain:    doc.Domain,
		Project:   doc.Project,
		EntityKey: doc.EntityKey,
		CreatedAt: doc.CreatedAt,
		Before:    beforeRaw,
		After:     afterRaw,
	}, nil
}

func snapshotRaw(value bson.RawValue) (json.RawMessage, error) {
	if value.IsZero() || value.Type == bsontype.Null {
		return nil, nil
	}
	if value.Type != bsontype.EmbeddedDocument {
		return nil, fmt.Errorf("invalid audit snapshot")
	}

	var decoded bson.M
	if err := bson.Unmarshal(value.Value, &decoded); err != nil {
		return nil, err
	}
	return json.Marshal(decoded)
}
