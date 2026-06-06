package handlers

import (
	"context"
	"errors"
	pb "restaurant_manager/gen/order_item"
	"restaurant_manager/internal/models"
	"restaurant_manager/internal/services"
	"strconv"
)

type OrderItemHandler struct {
	pb.UnimplementedOrderItemServiceServer
	service services.OrderItemService
}

func NewOrderItemHandler(s services.OrderItemService) *OrderItemHandler {
	return &OrderItemHandler{service: s}
}

func (h *OrderItemHandler) AddOrderItem(ctx context.Context, req *pb.OrderItemRequest) (*pb.MessageResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	item := &models.OrderItem{
		OrderID:  uint(req.OrderId),
		FoodID:   uint(req.FoodId),
		Quantity: int(req.Quantity),
	}

	if err := h.service.AddOrderItem(userID, item); err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "order item added successfully",
	}, nil
}

func (h *OrderItemHandler) GetOrderItems(ctx context.Context, req *pb.GetOrderItemsRequest) (*pb.GetOrderItemsResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	orderID, err := strconv.ParseUint(req.OrderId, 10, 64)
	if err != nil {
		return nil, err
	}

	items, err := h.service.GetOrderItems(userID, uint(orderID))
	if err != nil {
		return nil, err
	}

	var result []*pb.OrderItem

	for _, item := range items {
		result = append(result, &pb.OrderItem{
			Id:         strconv.FormatUint(uint64(item.ID), 10),
			OrderId:    int64(item.OrderID),
			FoodId:     int64(item.FoodID),
			FoodName:   item.Food.Name,
			Quantity:   int32(item.Quantity),
			Price:      item.Price,
			TotalPrice: item.Price * float64(item.Quantity),
		})
	}

	return &pb.GetOrderItemsResponse{
		Items: result,
	}, nil
}

func (h *OrderItemHandler) UpdateOrderItem(ctx context.Context, req *pb.UpdateOrderItemRequest) (*pb.MessageResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	itemID, err := strconv.ParseUint(req.Id, 10, 64)
	if err != nil {
		return nil, err
	}

	if err := h.service.UpdateOrderItem(
		userID,
		uint(itemID),
		int(req.Quantity),
	); err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "order item updated successfully",
	}, nil
}

func (h *OrderItemHandler) DeleteOrderItem(ctx context.Context, req *pb.DeleteOrderItemRequest) (*pb.MessageResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	itemID, err := strconv.ParseUint(req.Id, 10, 64)
	if err != nil {
		return nil, err
	}

	if err := h.service.DeleteOrderItem(
		userID,
		uint(itemID),
	); err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "order item deleted successfully",
	}, nil
}

func (h *OrderItemHandler) ClearOrderItems(ctx context.Context, req *pb.ClearOrderItemsRequest) (*pb.MessageResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	if err := h.service.ClearOrderItems(
		userID,
		uint(req.OrderId),
	); err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "order items cleared successfully",
	}, nil
}

func (h *OrderItemHandler) GetOrderItem(ctx context.Context, req *pb.GetOrderItemRequest) (*pb.OrderItem, error) {

	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	itemID, err := strconv.ParseUint(req.Id, 10, 64)
	if err != nil {
		return nil, err
	}

	item, err := h.service.GetOrderItem(userID, uint(itemID))
	if err != nil {
		return nil, err
	}

	return &pb.OrderItem{
		Id:         strconv.FormatUint(uint64(item.ID), 10),
		OrderId:    int64(item.OrderID),
		FoodId:     int64(item.FoodID),
		FoodName:   item.Food.Name,
		Quantity:   int32(item.Quantity),
		Price:      item.Price,
		TotalPrice: item.Price * float64(item.Quantity),
	}, nil
}
