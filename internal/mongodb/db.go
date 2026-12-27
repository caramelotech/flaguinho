package mongodb

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type CollectionName string

func (c CollectionName) String() string {
	return string(c)
}

type IndexModel string

func (c IndexModel) String() string {
	return string(c)
}

// CreateUniqueIndex creates a unique index on the collection with timeout of 2 seconds
func CreateUniqueIndex(collection *mongo.Collection, indexModel IndexModel) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	idxModel := mongo.IndexModel{
		Keys:    bson.M{indexModel.String(): 1},
		Options: options.Index().SetUnique(true),
	}

	_, err := collection.Indexes().CreateOne(ctx, idxModel)
	return err
}

// CreateUniqueCompoundIndex creates a unique compound index over the given fields
// (in order) with timeout of 2 seconds.
func CreateUniqueCompoundIndex(collection *mongo.Collection, fields ...IndexModel) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	keys := bson.D{}
	for _, f := range fields {
		keys = append(keys, bson.E{Key: f.String(), Value: 1})
	}

	idxModel := mongo.IndexModel{
		Keys:    keys,
		Options: options.Index().SetUnique(true),
	}

	_, err := collection.Indexes().CreateOne(ctx, idxModel)
	return err
}

// CreateIndex creates a non-unique index on the collection with timeout of 2 seconds.
func CreateIndex(collection *mongo.Collection, indexModel IndexModel) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	idxModel := mongo.IndexModel{
		Keys: bson.M{indexModel.String(): 1},
	}

	_, err := collection.Indexes().CreateOne(ctx, idxModel)
	return err
}

// CreateCompoundIndex creates a non-unique compound index over the given fields
// (in order) with timeout of 2 seconds.
func CreateCompoundIndex(collection *mongo.Collection, fields ...IndexModel) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	keys := bson.D{}
	for _, f := range fields {
		keys = append(keys, bson.E{Key: f.String(), Value: 1})
	}

	idxModel := mongo.IndexModel{
		Keys: keys,
	}

	_, err := collection.Indexes().CreateOne(ctx, idxModel)
	return err
}

// CreateTTLIndex creates a TTL index on the given field with timeout of 2 seconds.
func CreateTTLIndex(collection *mongo.Collection, field IndexModel, expireAfter time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	idxModel := mongo.IndexModel{
		Keys:    bson.M{field.String(): 1},
		Options: options.Index().SetExpireAfterSeconds(int32(expireAfter.Seconds())),
	}

	_, err := collection.Indexes().CreateOne(ctx, idxModel)
	return err
}
