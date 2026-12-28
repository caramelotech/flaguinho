package featureflag

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/caramelotech/flaguinho/internal/errorutils"
	"github.com/caramelotech/flaguinho/internal/mongodb"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoDBRepository struct {
	collection *mongo.Collection
	timeout    time.Duration
}

const (
	collectionName     = mongodb.CollectionName("featureflags")
	projectIndexModel  = mongodb.IndexModel("project")
	flagNameIndexModel = mongodb.IndexModel("flag_name")
)

func NewMongoDBFeatureFlagRepository(database *mongo.Database) (*MongoDBRepository, error) {
	collection := database.Collection(collectionName.String())

	err := mongodb.CreateUniqueCompoundIndex(collection, projectIndexModel, flagNameIndexModel)
	if err != nil {
		return nil, fmt.Errorf("error on create index: %w", err)
	}

	return &MongoDBRepository{
		collection: collection,
		timeout:    10 * time.Second,
	}, nil
}

func (mr *MongoDBRepository) SaveFF(ctx context.Context, project string, input Entity) error {
	ctx, cancel := context.WithTimeout(ctx, mr.timeout)
	defer cancel()

	filter := bson.M{projectIndexModel.String(): project, flagNameIndexModel.String(): input.FlagName}
	update := bson.M{
		"$set": bson.M{
			id:                         input.ID,
			projectIndexModel.String(): project,
			flagName:                   input.FlagName,
			strategies:                 input.Strategies,
			active:                     input.Active,
			createdAt:                  input.CreatedAt,
			version:                    input.Version.Normalize(),
		},
	}

	opts := options.Update().SetUpsert(true)
	_, err := mr.collection.UpdateOne(ctx, filter, update, opts)
	if err != nil {
		return err
	}

	return nil
}

func (mr *MongoDBRepository) CreateFF(ctx context.Context, project string, input Entity) error {
	ctx, cancel := context.WithTimeout(ctx, mr.timeout)
	defer cancel()

	input.Project = project
	input.Version = input.Version.Normalize()
	_, err := mr.collection.InsertOne(ctx, input)
	if mongo.IsDuplicateKeyError(err) {
		return ErrFlagExists
	}
	return err
}

// unchangedFilter casa a flag só enquanto ela tem o id e a version lidos. Em
// documento antigo o campo pode faltar, e null no $in também casa campo ausente.
func unchangedFilter(project, name string, flagID uuid.UUID, expectedVersion Version) bson.M {
	filter := bson.M{
		projectIndexModel.String():  project,
		flagNameIndexModel.String(): name,
		id:                          flagID,
		version:                     expectedVersion.Normalize(),
	}
	if flagID == uuid.Nil {
		filter[id] = bson.M{"$in": bson.A{uuid.Nil, nil}}
	}
	if expectedVersion.Normalize() == 1 {
		filter[version] = bson.M{"$in": bson.A{1, 0, nil}}
	}
	return filter
}

func (mr *MongoDBRepository) SaveFFIfVersion(ctx context.Context, project string, input Entity, expectedVersion Version) error {
	ctx, cancel := context.WithTimeout(ctx, mr.timeout)
	defer cancel()

	filter := unchangedFilter(project, input.FlagName, input.ID, expectedVersion)

	update := bson.M{
		"$set": bson.M{
			id:                         input.ID,
			projectIndexModel.String(): project,
			flagName:                   input.FlagName,
			strategies:                 input.Strategies,
			active:                     input.Active,
			createdAt:                  input.CreatedAt,
			version:                    input.Version.Normalize(),
		},
	}

	result, err := mr.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return ErrVersionMismatch
	}

	return nil
}

func (mr *MongoDBRepository) GetFF(ctx context.Context, project, key string) (Entity, error) {
	ctx, cancel := context.WithTimeout(ctx, mr.timeout)
	defer cancel()

	filter := bson.M{projectIndexModel.String(): project, flagNameIndexModel.String(): key}
	var entity Entity

	err := mr.collection.FindOne(ctx, filter).Decode(&entity)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return Entity{}, errorutils.NewNotFoundError("featureflag")
		}
		return Entity{}, err
	}

	entity.Version = entity.Version.Normalize()
	return entity, nil
}

func (mr *MongoDBRepository) GetAllFF(ctx context.Context, project string) (map[string]Entity, error) {
	ctx, cancel := context.WithTimeout(ctx, mr.timeout)
	defer cancel()

	cursor, err := mr.collection.Find(ctx, bson.M{projectIndexModel.String(): project})
	if err != nil {
		return map[string]Entity{}, err
	}
	defer cursor.Close(ctx)

	result := make(map[string]Entity)
	for cursor.Next(ctx) {
		var entity Entity
		if err := cursor.Decode(&entity); err != nil {
			return map[string]Entity{}, err
		}
		entity.Version = entity.Version.Normalize()
		result[entity.FlagName] = entity
	}

	if err := cursor.Err(); err != nil {
		return map[string]Entity{}, err
	}

	return result, nil
}

func (mr *MongoDBRepository) ListProjects(ctx context.Context) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, mr.timeout)
	defer cancel()

	results, err := mr.collection.Distinct(ctx, projectIndexModel.String(), bson.M{})
	if err != nil {
		return nil, err
	}

	projects := make([]string, 0, len(results))
	for _, result := range results {
		if project, ok := result.(string); ok {
			projects = append(projects, project)
		}
	}

	sort.Strings(projects)

	return projects, nil
}

func (mr *MongoDBRepository) DeleteFFIfVersion(ctx context.Context, project, key string, flagID uuid.UUID, expectedVersion Version) error {
	ctx, cancel := context.WithTimeout(ctx, mr.timeout)
	defer cancel()

	filter := unchangedFilter(project, key, flagID, expectedVersion)

	result, err := mr.collection.DeleteOne(ctx, filter)
	if err != nil {
		return err
	}
	if result.DeletedCount == 0 {
		return ErrVersionMismatch
	}

	return nil
}

func (mr *MongoDBRepository) DeleteFF(ctx context.Context, project, key string) error {
	ctx, cancel := context.WithTimeout(ctx, mr.timeout)
	defer cancel()

	filter := bson.M{projectIndexModel.String(): project, flagNameIndexModel.String(): key}
	result, err := mr.collection.DeleteOne(ctx, filter)
	if err != nil {
		return err
	}

	if result.DeletedCount == 0 {
		return errorutils.NewNotFoundError("featureflag")
	}

	return nil
}
