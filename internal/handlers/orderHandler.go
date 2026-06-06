package handlers

import (
	"context"
	"errors"
	pb "restaurant_manager/gen/order"
	"restaurant_manager/internal/models"
	"restaurant_manager/internal/services"
	"strconv"
)

type OrderHandler struct {
	pb.UnsafeOrderServiceServer
	service services.OrderService
}

func NewOrderHandler(s services.OrderService) *OrderHandler {
	return &OrderHandler{service: s}
}

func (h *OrderHandler) CreateOrder(ctx context.Context, req *pb.OrderRequest) (*pb.MessageResponse, error) {
	order := &models.Order{
		TableID: uint(req.TableId),
		Status:  "pending",
	}

	if err := h.service.CreateOrder(order); err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "order created successfully",
	}, nil
}

func (h *OrderHandler) GetOrders(ctx context.Context, req *pb.Empty) (*pb.OrderResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	orders, err := h.service.GetOrders(userID)
	if err != nil {
		return nil, err
	}

	var result []*pb.Order

	for _, order := range orders {
		result = append(result, &pb.Order{
			Id:            strconv.FormatUint(uint64(order.ID), 10),
			TableId:       int64(order.TableID),
			Status:        order.Status,
			TotalPrice:    order.TotalPrice,
			TableNumber:   int32(order.Table.Number),
			TableCapacity: int32(order.Table.Capacity),
		})
	}

	return &pb.OrderResponse{
		Orders: result,
	}, nil
}

func (h *OrderHandler) GetOrder(ctx context.Context, req *pb.GetOrderRequest) (*pb.Order, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	orderID, err := strconv.ParseUint(req.Id, 10, 64)
	if err != nil {
		return nil, err
	}

	order, err := h.service.GetOrder(userID, uint(orderID))
	if err != nil {
		return nil, err
	}

	return &pb.Order{
		Id:            strconv.FormatUint(uint64(order.ID), 10),
		TableId:       int64(order.TableID),
		Status:        order.Status,
		TotalPrice:    order.TotalPrice,
		TableNumber:   int32(order.Table.Number),
		TableCapacity: int32(order.Table.Capacity),
	}, nil
}

func (h *OrderHandler) UpdateOrderStatus(ctx context.Context, req *pb.UpdateOrderStatusRequest) (*pb.MessageResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	orderID, err := strconv.ParseUint(req.Id, 10, 64)
	if err != nil {
		return nil, err
	}

	if err := h.service.UpdateOrderStatus(userID, uint(orderID), req.Status); err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "order status updated successfully",
	}, nil
}

func (h *OrderHandler) CancelOrder(ctx context.Context, req *pb.CancelOrderRequest) (*pb.MessageResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	orderID, err := strconv.ParseUint(req.Id, 10, 64)
	if err != nil {
		return nil, err
	}

	if err := h.service.CancelOrder(userID, uint(orderID)); err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "order cancelled successfully",
	}, nil
}

func (h *OrderHandler) DeleteOrder(ctx context.Context, req *pb.DeleteOrderRequest) (*pb.MessageResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	orderID, err := strconv.ParseUint(req.Id, 10, 64)
	if err != nil {
		return nil, err
	}

	if err := h.service.DeleteOrder(userID, uint(orderID)); err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "order deleted successfully",
	}, nil
}

func (h *OrderHandler) GetOrdersByStatus(ctx context.Context, req *pb.GetOrdersByStatusRequest) (*pb.OrderResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	orders, err := h.service.GetOrdersByStatus(userID, req.Status)
	if err != nil {
		return nil, err
	}

	var result []*pb.Order
	for _, order := range orders {
		result = append(result, &pb.Order{
			Id:            strconv.FormatUint(uint64(order.ID), 10),
			TableId:       int64(order.TableID),
			Status:        order.Status,
			TotalPrice:    order.TotalPrice,
			TableNumber:   int32(order.Table.Number),
			TableCapacity: int32(order.Table.Capacity),
		})
	}

	return &pb.OrderResponse{
		Orders: result,
	}, nil
}

func (h *OrderHandler) GetOrderStatistics(ctx context.Context, req *pb.Empty) (*pb.OrderStatisticsResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	stats, err := h.service.GetOrderStatistics(userID)
	if err != nil {
		return nil, err
	}

	return &pb.OrderStatisticsResponse{
		TotalOrders:   stats.TotalOrders,
		PendingOrders: stats.PendingOrders,
		ServedOrders:  stats.ServedOrders,
		TotalRevenue:  stats.TotalRevenue,
	}, nil
}

func (h *OrderHandler) GetAllOrders(ctx context.Context, req *pb.Empty) (*pb.OrderResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	orders, err := h.service.GetAllOrders(userID)
	if err != nil {
		return nil, err
	}

	var result []*pb.Order
	for _, order := range orders {
		result = append(result, &pb.Order{
			Id:            strconv.FormatUint(uint64(order.ID), 10),
			TableId:       int64(order.TableID),
			Status:        order.Status,
			TotalPrice:    order.TotalPrice,
			TableNumber:   int32(order.Table.Number),
			TableCapacity: int32(order.Table.Capacity),
		})
	}

	return &pb.OrderResponse{
		Orders: result,
	}, nil
}
