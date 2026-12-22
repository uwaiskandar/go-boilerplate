package service

import (
	"context"
	"io"
	"testing"

	v1 "go-boilerplate/api/item/v1"
	"go-boilerplate/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
)

type stubRepo struct {
	created *biz.Item
}

func (s *stubRepo) Create(_ context.Context, item *biz.Item) (*biz.Item, error) {
	copied := *item
	copied.ID = "65170b42b99efdd0b07d42de"
	s.created = &copied
	return &copied, nil
}

func (s *stubRepo) FindByID(_ context.Context, id string) (*biz.Item, error) {
	if s.created == nil || s.created.ID != id {
		return nil, v1.ErrorItemNotFound("not found")
	}
	return s.created, nil
}

func (s *stubRepo) List(_ context.Context, _, _ int32) ([]*biz.Item, int64, error) {
	if s.created == nil {
		return []*biz.Item{}, 0, nil
	}
	return []*biz.Item{s.created}, 1, nil
}

func (s *stubRepo) Update(_ context.Context, item *biz.Item) (*biz.Item, error) {
	if s.created == nil || s.created.ID != item.ID {
		return nil, v1.ErrorItemNotFound("not found")
	}
	s.created.Name = item.Name
	s.created.Description = item.Description
	s.created.Price = item.Price
	return s.created, nil
}

func (s *stubRepo) Delete(_ context.Context, id string) error {
	if s.created == nil || s.created.ID != id {
		return v1.ErrorItemNotFound("not found")
	}
	s.created = nil
	return nil
}

func TestItemService_CRUD(t *testing.T) {
	logger := log.NewStdLogger(io.Discard)
	uc := biz.NewItemUsecase(&stubRepo{}, logger)
	svc := NewItemService(uc)
	ctx := context.Background()

	created, err := svc.CreateItem(ctx, &v1.CreateItemRequest{
		Sku:         "SKU-100",
		Name:        "Monitor",
		Description: "27-inch 4K",
		Price:       399.99,
	})
	if err != nil {
		t.Fatalf("CreateItem failed: %v", err)
	}
	if created.GetItem().GetId() == "" {
		t.Fatal("expected generated item id")
	}

	id := created.GetItem().GetId()
	got, err := svc.GetItem(ctx, &v1.GetItemRequest{Id: id})
	if err != nil {
		t.Fatalf("GetItem failed: %v", err)
	}
	if got.GetItem().GetSku() != "SKU-100" {
		t.Fatalf("unexpected sku: %s", got.GetItem().GetSku())
	}

	list, err := svc.ListItems(ctx, &v1.ListItemsRequest{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListItems failed: %v", err)
	}
	if list.GetTotal() != 1 || len(list.GetItems()) != 1 {
		t.Fatalf("expected 1 item, got total=%d len=%d", list.GetTotal(), len(list.GetItems()))
	}

	updated, err := svc.UpdateItem(ctx, &v1.UpdateItemRequest{
		Id:          id,
		Name:        "Monitor Pro",
		Description: "27-inch 5K",
		Price:       599.99,
	})
	if err != nil {
		t.Fatalf("UpdateItem failed: %v", err)
	}
	if updated.GetItem().GetName() != "Monitor Pro" {
		t.Fatalf("expected updated name, got %q", updated.GetItem().GetName())
	}

	if _, err := svc.DeleteItem(ctx, &v1.DeleteItemRequest{Id: id}); err != nil {
		t.Fatalf("DeleteItem failed: %v", err)
	}

	if _, err := svc.GetItem(ctx, &v1.GetItemRequest{Id: id}); !v1.IsItemNotFound(err) {
		t.Fatalf("expected ITEM_NOT_FOUND after delete, got %v", err)
	}
}
