package flagmetrics

import (
	"context"
	"testing"
	"time"

	"github.com/caramelotech/flaguinho/internal/mongodb/mongodbtest"
	"go.mongodb.org/mongo-driver/bson"
)

func TestMongoDBStore_IndexesAndMerge(t *testing.T) {
	db := mongodbtest.NewDatabase(t)
	store, err := NewMongoDBStore(db)
	if err != nil {
		t.Fatalf("NewMongoDBStore() error = %v", err)
	}

	t.Run("004-06 collection and indexes", func(t *testing.T) {
		names, err := db.ListCollectionNames(context.Background(), bson.M{"name": "flag_read_metrics"})
		if err != nil {
			t.Fatal(err)
		}
		if len(names) != 1 {
			t.Fatalf("collections = %v, want flag_read_metrics", names)
		}

		cursor, err := db.Collection("flag_read_metrics").Indexes().List(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		var indexes []bson.M
		if err := cursor.All(context.Background(), &indexes); err != nil {
			t.Fatal(err)
		}

		var unique, query, ttl bool
		for _, index := range indexes {
			keys, _ := index["key"].(bson.M)
			if keys == nil {
				if ordered, ok := index["key"].(bson.D); ok {
					keys = bson.M{}
					for _, item := range ordered {
						keys[item.Key] = item.Value
					}
				}
			}
			_, hasProject := keys["project"]
			_, hasEvent := keys["event_id"]
			_, hasFlag := keys["flag_name"]
			_, hasEventAt := keys["event_at"]
			if hasProject && hasEvent && index["unique"] == true {
				unique = true
			}
			if hasProject && hasFlag && hasEventAt && index["unique"] != true {
				query = true
			}
			if hasEventAt && !hasProject {
				switch expire := index["expireAfterSeconds"].(type) {
				case int32:
					ttl = expire == 2592000
				case int64:
					ttl = expire == 2592000
				case float64:
					ttl = expire == 2592000
				}
			}
		}
		if !unique || !query || !ttl {
			t.Fatalf("indexes = %#v, want unique project+event_id, query project+flag_name+event_at, TTL 30 days", indexes)
		}
	})

	t.Run("004-10 duplicate merge keeps the stored value", func(t *testing.T) {
		event := Event{
			EventID:  "550e8400-e29b-41d4-a716-446655440000",
			FlagName: "checkout_v2",
			Type:     "read",
			EventAt:  time.Now().UTC(),
			Value:    true,
		}
		if _, err := store.Merge(context.Background(), "checkout", []Event{event}); err != nil {
			t.Fatal(err)
		}
		event.Value = false
		result, err := store.Merge(context.Background(), "checkout", []Event{event})
		if err != nil {
			t.Fatal(err)
		}
		if result.Duplicates != 1 {
			t.Fatalf("Duplicates = %d, want 1", result.Duplicates)
		}

		var stored struct {
			Value bool `bson:"value"`
		}
		err = db.Collection("flag_read_metrics").FindOne(context.Background(), bson.M{
			"project":  "checkout",
			"event_id": event.EventID,
		}).Decode(&stored)
		if err != nil {
			t.Fatal(err)
		}
		if !stored.Value {
			t.Fatal("stored value = false, want true")
		}
	})
}
