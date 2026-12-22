package biz

import (
	"context"
	"strings"
	"time"

	v1 "go-boilerplate/api/item/v1"

	"github.com/go-kratos/kratos/v2/log"
)

const (
	defaultPage     int32 = 1
	defaultPageSize int32 = 20
	maxPageSize     int32 = 100
)

// Item is the domain entity representing a catalog item.
type Item struct {
	ID          string
	SKU         string
	Name        string
	Description string
	Price       float64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// ItemRepo defines the persistence interface implemented by internal/data.
type ItemRepo interface {
	Create(ctx context.Context, item *Item) (*Item, error)
	FindByID(ctx context.Context, id string) (*Item, error)
	List(ctx context.Context, page, pageSize int32) ([]*Item, int64, error)
	Update(ctx context.Context, item *Item) (*Item, error)
	Delete(ctx context.Context, id string) error
}

// ItemUsecase orchestrates business rules for items.
type ItemUsecase struct {
	repo ItemRepo
	log  *log.Helper
}

// NewItemUsecase constructs an ItemUsecase.
func NewItemUsecase(repo ItemRepo, logger log.Logger) *ItemUsecase {
	return &ItemUsecase{
		repo: repo,
		log:  log.NewHelper(log.With(logger, "module", "biz/item")),
	}
}

// CreateItem validates input and creates a new item.
func (uc *ItemUsecase) CreateItem(ctx context.Context, item *Item) (*Item, error) {
	item.SKU = strings.TrimSpace(item.SKU)
	item.Name = strings.TrimSpace(item.Name)
	item.Description = strings.TrimSpace(item.Description)

	if item.SKU == "" {
		return nil, v1.ErrorItemInvalidArgument("sku is required")
	}
	if item.Name == "" {
		return nil, v1.ErrorItemInvalidArgument("name is required")
	}
	if item.Price < 0 {
		return nil, v1.ErrorItemInvalidArgument("price must be non-negative")
	}

	now := time.Now().UTC()
	item.CreatedAt = now
	item.UpdatedAt = now

	uc.log.WithContext(ctx).Infof("creating item with sku=%s", item.SKU)
	return uc.repo.Create(ctx, item)
}

// GetItem retrieves an item by ID.
func (uc *ItemUsecase) GetItem(ctx context.Context, id string) (*Item, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, v1.ErrorItemInvalidArgument("id is required")
	}
	return uc.repo.FindByID(ctx, id)
}

// ListItems returns a paginated list of items and total count.
func (uc *ItemUsecase) ListItems(ctx context.Context, page, pageSize int32) ([]*Item, int64, int32, int32, error) {
	if page < 1 {
		page = defaultPage
	}
	if pageSize < 1 {
		pageSize = defaultPageSize
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}

	items, total, err := uc.repo.List(ctx, page, pageSize)
	if err != nil {
		return nil, 0, page, pageSize, err
	}
	return items, total, page, pageSize, nil
}

// UpdateItem validates and updates mutable fields of an item.
func (uc *ItemUsecase) UpdateItem(ctx context.Context, item *Item) (*Item, error) {
	item.ID = strings.TrimSpace(item.ID)
	item.Name = strings.TrimSpace(item.Name)
	item.Description = strings.TrimSpace(item.Description)

	if item.ID == "" {
		return nil, v1.ErrorItemInvalidArgument("id is required")
	}
	if item.Name == "" {
		return nil, v1.ErrorItemInvalidArgument("name is required")
	}
	if item.Price < 0 {
		return nil, v1.ErrorItemInvalidArgument("price must be non-negative")
	}

	item.UpdatedAt = time.Now().UTC()
	return uc.repo.Update(ctx, item)
}

// DeleteItem removes an item by ID.
func (uc *ItemUsecase) DeleteItem(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return v1.ErrorItemInvalidArgument("id is required")
	}
	return uc.repo.Delete(ctx, id)
}
