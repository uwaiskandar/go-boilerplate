package data

import (
	"context"
	"fmt"
	"time"

	"go-boilerplate/internal/conf"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewItemRepo)

const defaultMongoTimeout = 5 * time.Second

// Data wraps shared infrastructure clients (MongoDB).
type Data struct {
	client  *mongo.Client
	db      *mongo.Database
	timeout time.Duration
}

// NewData initializes the MongoDB client, verifies connectivity, ensures indexes,
// and returns a cleanup function invoked during graceful shutdown.
func NewData(c *conf.Data, logger log.Logger) (*Data, func(), error) {
	helper := log.NewHelper(log.With(logger, "module", "data/mongodb"))

	if c == nil || c.Mongodb == nil {
		return nil, nil, fmt.Errorf("mongodb configuration is required")
	}
	if c.Mongodb.Uri == "" {
		return nil, nil, fmt.Errorf("mongodb uri is required")
	}
	if c.Mongodb.Database == "" {
		return nil, nil, fmt.Errorf("mongodb database name is required")
	}

	timeout := defaultMongoTimeout
	if c.Mongodb.Timeout != nil && c.Mongodb.Timeout.AsDuration() > 0 {
		timeout = c.Mongodb.Timeout.AsDuration()
	}

	clientOpts := options.Client().ApplyURI(c.Mongodb.Uri)
	if c.Mongodb.MaxPoolSize > 0 {
		clientOpts.SetMaxPoolSize(c.Mongodb.MaxPoolSize)
	}

	client, err := mongo.Connect(clientOpts)
	if err != nil {
		return nil, nil, fmt.Errorf("connect mongodb: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := client.Database("admin").RunCommand(pingCtx, bson.D{{Key: "ping", Value: 1}}).Err(); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, nil, fmt.Errorf("ping mongodb: %w", err)
	}

	db := client.Database(c.Mongodb.Database)
	d := &Data{
		client:  client,
		db:      db,
		timeout: timeout,
	}

	if err := ensureItemIndexes(pingCtx, db); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, nil, fmt.Errorf("ensure mongodb indexes: %w", err)
	}

	helper.Infof("connected to mongodb database=%s", c.Mongodb.Database)

	cleanup := func() {
		helper.Info("closing mongodb connection")
		disconnectCtx, disconnectCancel := context.WithTimeout(context.Background(), timeout)
		defer disconnectCancel()
		if err := client.Disconnect(disconnectCtx); err != nil {
			helper.Errorf("failed to disconnect mongodb: %v", err)
		}
	}

	return d, cleanup, nil
}
