package mongo

import (
	"context"
	"strings"

	"github.com/tidepool-org/platform/sort"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tidepool-org/platform/errors"
	"github.com/tidepool-org/platform/page"
	storeStructured "github.com/tidepool-org/platform/store/structured"
)

// The collection is not embedded, so a collection method is only reachable once added here, choosing whether it
// honors a server timeout.
type Repository struct {
	collection          *mongo.Collection
	serverTimeoutClient *ServerTimeoutClient
}

func NewRepository(collection *mongo.Collection, serverTimeoutClient *ServerTimeoutClient) (*Repository, error) {
	if collection == nil {
		return nil, errors.New("collection is missing")
	}
	if serverTimeoutClient == nil {
		return nil, errors.New("server timeout client is missing")
	}

	return &Repository{
		collection:          collection,
		serverTimeoutClient: serverTimeoutClient,
	}, nil
}

func (r *Repository) Database() *mongo.Database {
	return r.collection.Database()
}

func (r *Repository) Name() string {
	return r.collection.Name()
}

func (r *Repository) Indexes() mongo.IndexView {
	return r.collection.Indexes()
}

func (r *Repository) Drop(ctx context.Context) error {
	return r.collection.Drop(ctx)
}

func (r *Repository) Find(ctx context.Context, filter interface{}, opts ...*options.FindOptions) (*mongo.Cursor, error) {
	return r.collection.Find(ctx, filter, opts...)
}

func (r *Repository) FindOne(ctx context.Context, filter interface{}, opts ...*options.FindOneOptions) *mongo.SingleResult {
	return r.collection.FindOne(ctx, filter, opts...)
}

func (r *Repository) CountDocuments(ctx context.Context, filter interface{}, opts ...*options.CountOptions) (int64, error) {
	return r.collection.CountDocuments(ctx, filter, opts...)
}

func (r *Repository) Distinct(ctx context.Context, fieldName string, filter interface{}, opts ...*options.DistinctOptions) ([]interface{}, error) {
	return r.collection.Distinct(ctx, fieldName, filter, opts...)
}

// A pipeline ending in $merge or $out writes, but the driver omits maxTimeMS from an aggregate whose context has a
// deadline and fixes any MaxTime before it checks out a connection, so it is refused rather than written late.
func (r *Repository) Aggregate(ctx context.Context, pipeline interface{}, opts ...*options.AggregateOptions) (*mongo.Cursor, error) {
	if _, ok := storeStructured.ServerTimeoutFromContext(ctx); ok && hasOutputStage(pipeline) {
		return nil, errors.New("aggregate with an output stage is not supported with a server timeout")
	}
	return r.collection.Aggregate(ctx, pipeline, opts...)
}

// A pipeline that does not marshal is left for the driver to report.
func hasOutputStage(pipeline interface{}) bool {
	document, err := bson.Marshal(bson.D{{Key: "pipeline", Value: pipeline}})
	if err != nil {
		return false
	}
	stages, ok := bson.Raw(document).Lookup("pipeline").ArrayOK()
	if !ok {
		return false
	}
	values, err := stages.Values()
	if err != nil || len(values) == 0 {
		return false
	}
	stage, ok := values[len(values)-1].DocumentOK()
	if !ok {
		return false
	}
	element, err := stage.IndexErr(0)
	return err == nil && (element.Key() == "$merge" || element.Key() == "$out")
}

// A write whose context sets a server timeout runs on the server timeout client, so the server stops it by then.
func (r *Repository) writeCollection(ctx context.Context) (context.Context, *mongo.Collection, context.CancelFunc, error) {
	timeout, ok := storeStructured.ServerTimeoutFromContext(ctx)
	if !ok {
		return ctx, r.collection, func() {}, nil
	}
	client, err := r.serverTimeoutClient.Client()
	if err != nil {
		return ctx, nil, func() {}, err
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	return ctx, client.Database(r.collection.Database().Name()).Collection(r.collection.Name()), cancel, nil
}

func (r *Repository) InsertOne(ctx context.Context, document interface{}, opts ...*options.InsertOneOptions) (*mongo.InsertOneResult, error) {
	ctx, collection, cancel, err := r.writeCollection(ctx)
	defer cancel()
	if err != nil {
		return nil, err
	}
	return collection.InsertOne(ctx, document, opts...)
}

func (r *Repository) InsertMany(ctx context.Context, documents []interface{}, opts ...*options.InsertManyOptions) (*mongo.InsertManyResult, error) {
	ctx, collection, cancel, err := r.writeCollection(ctx)
	defer cancel()
	if err != nil {
		return nil, err
	}
	return collection.InsertMany(ctx, documents, opts...)
}

func (r *Repository) UpdateOne(ctx context.Context, filter interface{}, update interface{}, opts ...*options.UpdateOptions) (*mongo.UpdateResult, error) {
	ctx, collection, cancel, err := r.writeCollection(ctx)
	defer cancel()
	if err != nil {
		return nil, err
	}
	return collection.UpdateOne(ctx, filter, update, opts...)
}

func (r *Repository) UpdateMany(ctx context.Context, filter interface{}, update interface{}, opts ...*options.UpdateOptions) (*mongo.UpdateResult, error) {
	ctx, collection, cancel, err := r.writeCollection(ctx)
	defer cancel()
	if err != nil {
		return nil, err
	}
	return collection.UpdateMany(ctx, filter, update, opts...)
}

func (r *Repository) UpdateByID(ctx context.Context, id interface{}, update interface{}, opts ...*options.UpdateOptions) (*mongo.UpdateResult, error) {
	ctx, collection, cancel, err := r.writeCollection(ctx)
	defer cancel()
	if err != nil {
		return nil, err
	}
	return collection.UpdateByID(ctx, id, update, opts...)
}

func (r *Repository) ReplaceOne(ctx context.Context, filter interface{}, replacement interface{}, opts ...*options.ReplaceOptions) (*mongo.UpdateResult, error) {
	ctx, collection, cancel, err := r.writeCollection(ctx)
	defer cancel()
	if err != nil {
		return nil, err
	}
	return collection.ReplaceOne(ctx, filter, replacement, opts...)
}

func (r *Repository) DeleteOne(ctx context.Context, filter interface{}, opts ...*options.DeleteOptions) (*mongo.DeleteResult, error) {
	ctx, collection, cancel, err := r.writeCollection(ctx)
	defer cancel()
	if err != nil {
		return nil, err
	}
	return collection.DeleteOne(ctx, filter, opts...)
}

func (r *Repository) DeleteMany(ctx context.Context, filter interface{}, opts ...*options.DeleteOptions) (*mongo.DeleteResult, error) {
	ctx, collection, cancel, err := r.writeCollection(ctx)
	defer cancel()
	if err != nil {
		return nil, err
	}
	return collection.DeleteMany(ctx, filter, opts...)
}

func (r *Repository) BulkWrite(ctx context.Context, models []mongo.WriteModel, opts ...*options.BulkWriteOptions) (*mongo.BulkWriteResult, error) {
	ctx, collection, cancel, err := r.writeCollection(ctx)
	defer cancel()
	if err != nil {
		return nil, err
	}
	return collection.BulkWrite(ctx, models, opts...)
}

func (r *Repository) FindOneAndUpdate(ctx context.Context, filter interface{}, update interface{}, opts ...*options.FindOneAndUpdateOptions) *mongo.SingleResult {
	ctx, collection, cancel, err := r.writeCollection(ctx)
	defer cancel()
	if err != nil {
		return errorSingleResult(err)
	}
	return collection.FindOneAndUpdate(ctx, filter, update, opts...)
}

func (r *Repository) FindOneAndReplace(ctx context.Context, filter interface{}, replacement interface{}, opts ...*options.FindOneAndReplaceOptions) *mongo.SingleResult {
	ctx, collection, cancel, err := r.writeCollection(ctx)
	defer cancel()
	if err != nil {
		return errorSingleResult(err)
	}
	return collection.FindOneAndReplace(ctx, filter, replacement, opts...)
}

func (r *Repository) FindOneAndDelete(ctx context.Context, filter interface{}, opts ...*options.FindOneAndDeleteOptions) *mongo.SingleResult {
	ctx, collection, cancel, err := r.writeCollection(ctx)
	defer cancel()
	if err != nil {
		return errorSingleResult(err)
	}
	return collection.FindOneAndDelete(ctx, filter, opts...)
}

func errorSingleResult(err error) *mongo.SingleResult {
	return mongo.NewSingleResultFromDocument(bson.D{}, err, nil)
}

func (r *Repository) CreateAllIndexes(ctx context.Context, indexes []mongo.IndexModel) error {
	if ctx == nil {
		ctx = context.Background()
	}

	if len(indexes) > 0 {
		if _, err := r.Indexes().CreateMany(ctx, indexes); err != nil {
			return errors.Wrap(err, "unable to create indexes")
		}
	}

	return nil
}

func (r *Repository) FindOneByID(ctx context.Context, id primitive.ObjectID, model interface{}) error {
	return r.FindOne(ctx, bson.M{"_id": id}).Decode(model)
}

func (r *Repository) ConstructUpdate(set bson.M, unset bson.M, operators ...map[string]bson.M) bson.M {
	update := bson.M{}
	if len(set) > 0 {
		update["$set"] = set
	}
	if len(unset) > 0 {
		update["$unset"] = unset
	}
	for _, operator := range operators {
		for fieldKey, fieldValues := range operator {
			update = mergeUpdateField(update, fieldKey, fieldValues)
		}
	}
	if len(update) > 0 {
		return mergeUpdateField(update, "$inc", bson.M{"revision": 1})
	}
	return nil
}

func mergeUpdateField(update bson.M, fieldKey string, fieldValues bson.M) bson.M {
	var mergedFieldValues bson.M
	if raw, ok := update[fieldKey]; ok {
		mergedFieldValues, _ = raw.(bson.M)
	}
	if mergedFieldValues == nil {
		mergedFieldValues = bson.M{}
	}
	for key, value := range fieldValues {
		mergedFieldValues[key] = value
	}
	if len(mergedFieldValues) > 0 {
		update[fieldKey] = mergedFieldValues
	} else {
		delete(update, fieldKey)
	}
	return update
}

type QueryModifier func(query bson.M) bson.M

func ModifyQuery(query bson.M, queryModifiers ...QueryModifier) bson.M {
	if query == nil {
		return nil
	}
	for _, queryModifier := range queryModifiers {
		query = queryModifier(query)
	}
	return query
}

func NotDeleted(query bson.M) bson.M {
	if query == nil {
		return nil
	}
	query["deletedTime"] = bson.M{
		"$exists": false,
	}
	return query
}

// IsDup tells us whether the error passed in occurred because a duplicate existed.
// See https://jira.mongodb.org/browse/GODRIVER-972
func IsDup(err error) bool {
	writeException, ok := err.(mongo.WriteException)

	if !ok {
		return false
	}

	for _, writeError := range writeException.WriteErrors {
		return writeError.Code == 11000 || writeError.Code == 11001 || writeError.Code == 12582 || writeError.Code == 16460 && strings.Contains(writeError.Message, " E11000 ")
	}

	return false
}

func FindWithPagination(pagination *page.Pagination) *options.FindOptions {
	return options.Find().
		SetSkip(int64(pagination.Page * pagination.Size)).
		SetLimit(int64(pagination.Size))
}

// SortDocument returns the sort by the keys of the field of each sort in turn, in its direction, or an error for a
// field without keys.
func SortDocument(sorts *sort.Sorts, keys map[string][]string) (bson.D, error) {
	document := bson.D{}
	for _, entry := range *sorts {
		fieldKeys, ok := keys[*entry.Field]
		if !ok {
			return nil, errors.Newf("sort field %q is not supported", *entry.Field)
		}
		direction := 1
		if entry.IsDescending() {
			direction = -1
		}
		for _, key := range fieldKeys {
			document = append(document, bson.E{Key: key, Value: direction})
		}
	}
	return document, nil
}
