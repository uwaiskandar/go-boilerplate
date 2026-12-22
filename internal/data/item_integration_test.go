//go:build integration

package data

import (
	"context"
	"io"
	"os"
	"testing"
	"time"

	v1 "go-boilerplate/api/item/v1"
	"go-boilerplate/internal/biz"
	"go-boilerplate/internal/conf"

	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/durationpb"
)

func TestItemRepo_Integration(t *testing.T) {
	uri := os.Getenv("TEST_MONGO_URI")
	if uri == "" {
		uri = "mongodb://localhost:27017"
	}

	logger := log.NewStdLogger(io.Discard)
	d, cleanup, err := NewData(&conf.Data{
		Mongodb: &conf.Data_MongoDB{
			Uri:      uri,
			Database: "go_boilerplate_test",
			Timeout:  durationpb.New(5 * time.Second),
		},
	}, logger)
	if err != nil {
		t.Fatalf("NewData failed: %v", err)
	}
	defer func() {
		_ = d.db.Drop(context.Background())
		cleanup()
	}()

	repo := NewItemRepo(d, logger)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Millisecond)

	created, err := repo.Create(ctx, &biz.Item{
		SKU:         "INT-001",
		Name:        "Integration Item",
		Description: "Stored in MongoDB",
		Price:       42.5,
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	if _, err := repo.Create(ctx, &biz.Item{SKU: "INT-001", Name: "Dup", Price: 1, CreatedAt: now, UpdatedAt: now}); !v1.IsItemAlreadyExists(err) {
		t.Fatalf("expected ITEM_ALREADY_EXISTS for duplicate sku, got %v", err)
	}

	got, err := repo.FindByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("FindByID failed: %v", err)
	}
	if got.SKU != created.SKU {
		t.Fatalf("expected sku %q, got %q", created.SKU, got.SKU)
	}

	if err := repo.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
}
