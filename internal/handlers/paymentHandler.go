package handlers

import (
	"context"
	"errors"
	pb "restaurant_manager/gen/payment"
	"restaurant_manager/internal/services"
	"strconv"
)

type PaymentHandler struct {
	pb.UnimplementedPaymentServiceServer
	service services.PaymentService
}

func NewPaymentHandler(s services.PaymentService) *PaymentHandler {
	return &PaymentHandler{service: s}
}

func (h *PaymentHandler) CreatePayment(ctx context.Context, req *pb.PaymentRequest) (*pb.MessageResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	if err := h.service.CreatePayment(userID, uint(req.OrderId), req.Method); err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "payment created",
	}, nil
}

func (h *PaymentHandler) GetPayment(ctx context.Context, req *pb.GetPaymentRequest) (*pb.Payment, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	paymentID, err := strconv.ParseUint(req.Id, 10, 64)
	if err != nil {
		return nil, errors.New("invalid payment id")
	}

	payment, err := h.service.GetMyPayment(userID, uint(paymentID))
	if err != nil {
		return nil, err
	}

	return &pb.Payment{
		Id:      strconv.Itoa(int(payment.ID)),
		OrderId: int64(payment.OrderID),
		Amount:  payment.Amount,
		Method:  payment.Method,
		Status:  payment.Status,
	}, nil
}

func (h *PaymentHandler) GetPayments(ctx context.Context, req *pb.Empty) (*pb.GetPaymentsResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	payments, err := h.service.GetMyPayments(userID)
	if err != nil {
		return nil, err
	}

	var res []*pb.Payment

	for _, p := range payments {
		res = append(res, &pb.Payment{
			Id:      strconv.Itoa(int(p.ID)),
			OrderId: int64(p.OrderID),
			Amount:  p.Amount,
			Method:  p.Method,
			Status:  p.Status,
		})
	}

	return &pb.GetPaymentsResponse{
		Payments: res,
	}, nil
}

func (h *PaymentHandler) ConfirmPayment(ctx context.Context, req *pb.ConfirmPaymentRequest) (*pb.MessageResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	paymentID, err := strconv.ParseUint(req.Id, 10, 64)
	if err != nil {
		return nil, errors.New("invalid payment id")
	}

	err = h.service.ConfirmPayment(userID, uint(paymentID))
	if err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "payment confirmed",
	}, nil
}

func (h *PaymentHandler) CancelPayment(ctx context.Context, req *pb.CancelPaymentRequest) (*pb.MessageResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	paymentID, err := strconv.ParseUint(req.Id, 10, 64)
	if err != nil {
		return nil, errors.New("invalid payment id")
	}

	err = h.service.CancelPayment(userID, uint(paymentID))
	if err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "payment cancelled",
	}, nil
}

func (h *PaymentHandler) GetPaymentsByOrder(ctx context.Context, req *pb.GetPaymentsByOrderRequest) (*pb.GetPaymentsResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	payments, err := h.service.GetPaymentsByOrder(userID, uint(req.OrderId))
	if err != nil {
		return nil, err
	}

	var res []*pb.Payment

	for _, p := range payments {
		res = append(res, &pb.Payment{
			Id:      strconv.Itoa(int(p.ID)),
			OrderId: int64(p.OrderID),
			Amount:  p.Amount,
			Method:  p.Method,
			Status:  p.Status,
		})
	}

	return &pb.GetPaymentsResponse{
		Payments: res,
	}, nil
}

func (h *PaymentHandler) GetPaymentStats(ctx context.Context, req *pb.Empty) (*pb.PaymentStatsResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	stats, err := h.service.GetPaymentStats(userID)
	if err != nil {
		return nil, err
	}

	return &pb.PaymentStatsResponse{
		TotalIncome:     stats.TotalIncome,
		TotalPayments:   int32(stats.TotalPayments),
		SuccessPayments: int32(stats.SuccessPayments),
		FailedPayments:  int32(stats.FailedPayments),
	}, nil
}

func (h *PaymentHandler) RefundPayment(ctx context.Context, req *pb.RefundPaymentRequest) (*pb.MessageResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	paymentID, err := strconv.ParseUint(req.Id, 10, 64)
	if err != nil {
		return nil, errors.New("invalid payment id")
	}

	err = h.service.RefundPayment(userID, uint(paymentID))
	if err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "payment refunded",
	}, nil
}
