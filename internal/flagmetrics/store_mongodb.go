package flagmetrics

import (
	"context"
	"fmt"
	"time"

	"github.com/caramelotech/flaguinho/internal/mongodb"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	collectionName      = mongodb.CollectionName("flag_read_metrics")
	projectIndex        = mongodb.IndexModel("project")
	eventIDIndex        = mongodb.IndexModel("event_id")
	flagNameIndex       = mongodb.IndexModel("flag_name")
	eventAtIndex        = mongodb.IndexModel("event_at")
	metricsTTL          = 30 * 24 * time.Hour
	defaultStoreTimeout = 10 * time.Second
)

type MongoDBStore struct {
	database   *mongo.Database
	collection *mongo.Collection
	timeout    time.Duration
}

type document struct {
	Project  string    `bson:"project"`
	EventID  string    `bson:"event_id"`
	FlagName string    `bson:"flag_name"`
	Type     string    `bson:"type"`
	EventAt  time.Time `bson:"event_at"`
	Value    bool      `bson:"value"`
}

func NewMongoDBStore(database *mongo.Database) (*MongoDBStore, error) {
	collection := database.Collection(collectionName.String())

	if err := mongodb.CreateUniqueCompoundIndex(collection, projectIndex, eventIDIndex); err != nil {
		return nil, fmt.Errorf("error on create index: %w", err)
	}
	if err := mongodb.CreateCompoundIndex(collection, projectIndex, flagNameIndex, eventAtIndex); err != nil {
		return nil, fmt.Errorf("error on create index: %w", err)
	}
	if err := mongodb.CreateTTLIndex(collection, eventAtIndex, metricsTTL); err != nil {
		return nil, fmt.Errorf("error on create index: %w", err)
	}

	return &MongoDBStore{
		database:   database,
		collection: collection,
		timeout:    defaultStoreTimeout,
	}, nil
}

func (s *MongoDBStore) Merge(ctx context.Context, project string, events []Event) (MergeResult, error) {
	var result MergeResult
	opts := options.Update().SetUpsert(true)

	for _, event := range events {
		opCtx, cancel := context.WithTimeout(ctx, s.timeout)
		filter := bson.M{projectIndex.String(): project, eventIDIndex.String(): event.EventID}
		update := bson.M{"$setOnInsert": document{
			Project:  project,
			EventID:  event.EventID,
			FlagName: event.FlagName,
			Type:     event.Type,
			EventAt:  event.EventAt,
			Value:    event.Value,
		}}

		write, err := s.collection.UpdateOne(opCtx, filter, update, opts)
		cancel()
		if err != nil {
			if mongo.IsDuplicateKeyError(err) {
				result.Duplicates++
				continue
			}
			return result, err
		}
		if write.UpsertedCount > 0 {
			result.Accepted++
			continue
		}
		result.Duplicates++
	}

	return result, nil
}

func (s *MongoDBStore) Histogram(ctx context.Context, project, flagName string, from, to time.Time, step time.Duration) ([]Bucket, error) {
	unit, binSize, err := truncStep(step)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.D{
			{Key: projectIndex.String(), Value: project},
			{Key: flagNameIndex.String(), Value: flagName},
			{Key: eventAtIndex.String(), Value: bson.D{
				{Key: "$gte", Value: from},
				{Key: "$lt", Value: to},
			}},
		}}},
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: bson.D{{Key: "$dateTrunc", Value: bson.D{
				{Key: "date", Value: "$" + eventAtIndex.String()},
				{Key: "unit", Value: unit},
				{Key: "binSize", Value: binSize},
			}}}},
			{Key: "true", Value: bson.D{{Key: "$sum", Value: bson.D{{Key: "$cond", Value: bson.A{
				bson.D{{Key: "$eq", Value: bson.A{"$value", true}}},
				1,
				0,
			}}}}}},
			{Key: "false", Value: bson.D{{Key: "$sum", Value: bson.D{{Key: "$cond", Value: bson.A{
				bson.D{{Key: "$eq", Value: bson.A{"$value", true}}},
				0,
				1,
			}}}}}},
			{Key: "total", Value: bson.D{{Key: "$sum", Value: 1}}},
		}}},
		{{Key: "$sort", Value: bson.D{{Key: "_id", Value: 1}}}},
	}

	cursor, err := s.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	buckets := make([]Bucket, 0)
	for cursor.Next(ctx) {
		var row struct {
			At    time.Time `bson:"_id"`
			True  int       `bson:"true"`
			False int       `bson:"false"`
			Total int       `bson:"total"`
		}
		if err := cursor.Decode(&row); err != nil {
			return nil, err
		}
		buckets = append(buckets, Bucket{
			At:    row.At,
			True:  row.True,
			False: row.False,
			Total: row.Total,
		})
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	return buckets, nil
}

func (s *MongoDBStore) Ready(ctx context.Context) error {
	return s.database.Client().Ping(ctx, nil)
}

func truncStep(step time.Duration) (string, int, error) {
	switch step {
	case 5 * time.Minute:
		return "minute", 5, nil
	case time.Hour:
		return "hour", 1, nil
	default:
		return "", 0, fmt.Errorf("unsupported histogram step %s", step)
	}
}
