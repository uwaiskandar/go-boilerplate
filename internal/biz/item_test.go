package biz

import (
	"context"
	"io"
	"testing"

	v1 "go-boilerplate/api/item/v1"

	"github.com/go-kratos/kratos/v2/log"
)

type mockItemRepo struct {
	items map[string]*Item
}

func newMockItemRepo() *mockItemRepo {
	return &mockItemRepo{items: make(map[string]*Item)}
}

func (m *mockItemRepo) Create(_ context.Context, item *Item) (*Item, error) {
	for _, existing := range m.items {
		if existing.SKU == item.SKU {
			return nil, v1.ErrorItemAlreadyExists("sku already exists")
		}
	}
	copied := *item
	copied.ID = "65170b42b99efdd0b07d42de"
	m.items[copied.ID] = &copied
	return &copied, nil
}

func (m *mockItemRepo) FindByID(_ context.Context, id string) (*Item, error) {
	it, ok := m.items[id]
	if !ok {
		return nil, v1.ErrorItemNotFound("not found")
	}
	copied := *it
	return &copied, nil
}

func (m *mockItemRepo) List(_ context.Context, page, pageSize int32) ([]*Item, int64, error) {
	res := make([]*Item, 0, len(m.items))
	for _, it := range m.items {
		copied := *it
		res = append(res, &copied)
	}
	return res, int64(len(res)), nil
}

func (m *mockItemRepo) Update(_ context.Context, item *Item) (*Item, error) {
	existing, ok := m.items[item.ID]
	if !ok {
		return nil, v1.ErrorItemNotFound("not found")
	}
	existing.Name = item.Name
	existing.Description = item.Description
	existing.Price = item.Price
	existing.UpdatedAt = item.UpdatedAt
	copied := *existing
	return &copied, nil
}

func (m *mockItemRepo) Delete(_ context.Context, id string) error {
	if _, ok := m.items[id]; !ok {
		return v1.ErrorItemNotFound("not found")
	}
	delete(m.items, id)
	return nil
}

func TestItemUsecase_CreateAndGet(t *testing.T) {
	logger := log.NewStdLogger(io.Discard)
	uc := NewItemUsecase(newMockItemRepo(), logger)
	ctx := context.Background()

	created, err := uc.CreateItem(ctx, &Item{
		SKU:         "  SKU-001  ",
		Name:        "  Keyboard  ",
		Description: "Mechanical",
		Price:       99.5,
	})
	if err != nil {
		t.Fatalf("CreateItem failed: %v", err)
	}
	if created.SKU != "SKU-001" || created.Name != "Keyboard" {
		t.Fatalf("expected trimmed fields, got sku=%q name=%q", created.SKU, created.Name)
	}

	got, err := uc.GetItem(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetItem failed: %v", err)
	}
	if got.ID != created.ID {
		t.Fatalf("expected id %q, got %q", created.ID, got.ID)
	}
}

func TestItemUsecase_Validation(t *testing.T) {
	logger := log.NewStdLogger(io.Discard)
	uc := NewItemUsecase(newMockItemRepo(), logger)
	ctx := context.Background()

	cases := []struct {
		name string
		item *Item
	}{
		{name: "missing sku", item: &Item{Name: "Mouse", Price: 10}},
		{name: "missing name", item: &Item{SKU: "SKU-002", Price: 10}},
		{name: "negative price", item: &Item{SKU: "SKU-002", Name: "Mouse", Price: -1}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := uc.CreateItem(ctx, tc.item)
			if !v1.IsItemInvalidArgument(err) {
				t.Fatalf("expected ITEM_INVALID_ARGUMENT, got %v", err)
			}
		})
	}
}

func TestItemUsecase_ListPaginationDefaults(t *testing.T) {
	logger := log.NewStdLogger(io.Discard)
	uc := NewItemUsecase(newMockItemRepo(), logger)

	_, _, page, pageSize, err := uc.ListItems(context.Background(), 0, 500)
	if err != nil {
		t.Fatalf("ListItems failed: %v", err)
	}
	if page != defaultPage {
		t.Fatalf("expected page %d, got %d", defaultPage, page)
	}
	if pageSize != maxPageSize {
		t.Fatalf("expected pageSize %d, got %d", maxPageSize, pageSize)
	}
}
