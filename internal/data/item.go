package data

import (
	"context"
	"errors"
	"time"

	v1 "go-boilerplate/api/item/v1"
	"go-boilerplate/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const itemsCollection = "items"

type itemDoc struct {
	ID          bson.ObjectID `bson:"_id,omitempty"`
	SKU         string        `bson:"sku"`
	Name        string        `bson:"name"`
	Description string        `bson:"description"`
	Price       float64       `bson:"price"`
	CreatedAt   time.Time     `bson:"created_at"`
	UpdatedAt   time.Time     `bson:"updated_at"`
}

func (d *itemDoc) toDomain() *biz.Item {
	return &biz.Item{
		ID:          d.ID.Hex(),
		SKU:         d.SKU,
		Name:        d.Name,
		Description: d.Description,
		Price:       d.Price,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
}

func ensureItemIndexes(ctx context.Context, db *mongo.Database) error {
	_, err := db.Collection(itemsCollection).Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "sku", Value: 1}},
		Options: options.Index().SetUnique(true).SetName("uniq_sku"),
	})
	return err
}

type itemRepo struct {
	data *Data
	coll *mongo.Collection
	log  *log.Helper
}

// NewItemRepo constructs a MongoDB-backed biz.ItemRepo.
func NewItemRepo(data *Data, logger log.Logger) biz.ItemRepo {
	return &itemRepo{
		data: data,
		coll: data.db.Collection(itemsCollection),
		log:  log.NewHelper(log.With(logger, "module", "data/item")),
	}
}

func (r *itemRepo) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, r.data.timeout)
}

func (r *itemRepo) Create(ctx context.Context, item *biz.Item) (*biz.Item, error) {
	opCtx, cancel := r.withTimeout(ctx)
	defer cancel()

	doc := &itemDoc{
		ID:          bson.NewObjectID(),
		SKU:         item.SKU,
		Name:        item.Name,
		Description: item.Description,
		Price:       item.Price,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}

	if _, err := r.coll.InsertOne(opCtx, doc); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return nil, v1.ErrorItemAlreadyExists("item with sku %q already exists", item.SKU)
		}
		return nil, err
	}

	return doc.toDomain(), nil
}

func (r *itemRepo) FindByID(ctx context.Context, id string) (*biz.Item, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, v1.ErrorItemInvalidArgument("invalid item id %q", id)
	}

	opCtx, cancel := r.withTimeout(ctx)
	defer cancel()

	var doc itemDoc
	if err := r.coll.FindOne(opCtx, bson.D{{Key: "_id", Value: oid}}).Decode(&doc); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, v1.ErrorItemNotFound("item %q not found", id)
		}
		return nil, err
	}

	return doc.toDomain(), nil
}

func (r *itemRepo) List(ctx context.Context, page, pageSize int32) ([]*biz.Item, int64, error) {
	opCtx, cancel := r.withTimeout(ctx)
	defer cancel()

	total, err := r.coll.CountDocuments(opCtx, bson.D{})
	if err != nil {
		return nil, 0, err
	}

	skip := int64(page-1) * int64(pageSize)
	findOpts := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}}).
		SetSkip(skip).
		SetLimit(int64(pageSize))

	cursor, err := r.coll.Find(opCtx, bson.D{}, findOpts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(opCtx)

	var docs []itemDoc
	if err := cursor.All(opCtx, &docs); err != nil {
		return nil, 0, err
	}

	items := make([]*biz.Item, 0, len(docs))
	for i := range docs {
		items = append(items, docs[i].toDomain())
	}

	return items, total, nil
}

func (r *itemRepo) Update(ctx context.Context, item *biz.Item) (*biz.Item, error) {
	oid, err := bson.ObjectIDFromHex(item.ID)
	if err != nil {
		return nil, v1.ErrorItemInvalidArgument("invalid item id %q", item.ID)
	}

	opCtx, cancel := r.withTimeout(ctx)
	defer cancel()

	filter := bson.D{{Key: "_id", Value: oid}}
	update := bson.D{{Key: "$set", Value: bson.D{
		{Key: "name", Value: item.Name},
		{Key: "description", Value: item.Description},
		{Key: "price", Value: item.Price},
		{Key: "updated_at", Value: item.UpdatedAt},
	}}}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var updated itemDoc
	if err := r.coll.FindOneAndUpdate(opCtx, filter, update, opts).Decode(&updated); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, v1.ErrorItemNotFound("item %q not found", item.ID)
		}
		return nil, err
	}

	return updated.toDomain(), nil
}

func (r *itemRepo) Delete(ctx context.Context, id string) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return v1.ErrorItemInvalidArgument("invalid item id %q", id)
	}

	opCtx, cancel := r.withTimeout(ctx)
	defer cancel()

	res, err := r.coll.DeleteOne(opCtx, bson.D{{Key: "_id", Value: oid}})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return v1.ErrorItemNotFound("item %q not found", id)
	}

	return nil
}
