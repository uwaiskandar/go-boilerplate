package service

import (
	"context"

	v1 "go-boilerplate/api/item/v1"
	"go-boilerplate/internal/biz"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ItemService implements the generated gRPC v1.ItemServiceServer.
type ItemService struct {
	v1.UnimplementedItemServiceServer
	uc *biz.ItemUsecase
}

// NewItemService constructs an ItemService.
func NewItemService(uc *biz.ItemUsecase) *ItemService {
	return &ItemService{uc: uc}
}

func toProtoItem(item *biz.Item) *v1.Item {
	if item == nil {
		return nil
	}
	return &v1.Item{
		Id:          item.ID,
		Sku:         item.SKU,
		Name:        item.Name,
		Description: item.Description,
		Price:       item.Price,
		CreatedAt:   timestamppb.New(item.CreatedAt),
		UpdatedAt:   timestamppb.New(item.UpdatedAt),
	}
}

// CreateItem creates a new item.
func (s *ItemService) CreateItem(ctx context.Context, req *v1.CreateItemRequest) (*v1.ItemReply, error) {
	created, err := s.uc.CreateItem(ctx, &biz.Item{
		SKU:         req.GetSku(),
		Name:        req.GetName(),
		Description: req.GetDescription(),
		Price:       req.GetPrice(),
	})
	if err != nil {
		return nil, err
	}
	return &v1.ItemReply{Item: toProtoItem(created)}, nil
}

// GetItem fetches an item by ID.
func (s *ItemService) GetItem(ctx context.Context, req *v1.GetItemRequest) (*v1.ItemReply, error) {
	item, err := s.uc.GetItem(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return &v1.ItemReply{Item: toProtoItem(item)}, nil
}

// ListItems lists items with pagination.
func (s *ItemService) ListItems(ctx context.Context, req *v1.ListItemsRequest) (*v1.ListItemsReply, error) {
	items, total, page, pageSize, err := s.uc.ListItems(ctx, req.GetPage(), req.GetPageSize())
	if err != nil {
		return nil, err
	}

	protoItems := make([]*v1.Item, 0, len(items))
	for _, it := range items {
		protoItems = append(protoItems, toProtoItem(it))
	}

	return &v1.ListItemsReply{
		Items:    protoItems,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// UpdateItem updates an item's mutable fields.
func (s *ItemService) UpdateItem(ctx context.Context, req *v1.UpdateItemRequest) (*v1.ItemReply, error) {
	updated, err := s.uc.UpdateItem(ctx, &biz.Item{
		ID:          req.GetId(),
		Name:        req.GetName(),
		Description: req.GetDescription(),
		Price:       req.GetPrice(),
	})
	if err != nil {
		return nil, err
	}
	return &v1.ItemReply{Item: toProtoItem(updated)}, nil
}

// DeleteItem deletes an item by ID.
func (s *ItemService) DeleteItem(ctx context.Context, req *v1.DeleteItemRequest) (*emptypb.Empty, error) {
	if err := s.uc.DeleteItem(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
