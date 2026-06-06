package handlers

import (
	"context"
	"errors"
	pb "restaurant_manager/gen/reservation"
	"restaurant_manager/internal/services"
	"strconv"
	"time"
)

type ReservationHandler struct {
	pb.UnimplementedReservationServiceServer
	service services.ReservationService
}

func NewReservationHandler(s services.ReservationService) *ReservationHandler {
	return &ReservationHandler{service: s}
}

func (h *ReservationHandler) CreateReservation(ctx context.Context, req *pb.CreateReservationRequest) (*pb.MessageResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	reservedAt, err := time.Parse(time.RFC3339, req.ReservedAt)
	if err != nil {
		return nil, errors.New("invalid datetime format")
	}

	if err = h.service.CreateReservation(userID, uint(req.TableId), int(req.GuestsCount), reservedAt); err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "reservation created successfully",
	}, nil
}

func (h *ReservationHandler) GetReservations(ctx context.Context, req *pb.Empty) (*pb.GetReservationsResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	data, err := h.service.GetReservations(userID)
	if err != nil {
		return nil, err
	}

	var res []*pb.Reservation

	for _, r := range data {
		res = append(res, &pb.Reservation{
			Id:          strconv.Itoa(int(r.ID)),
			UserId:      int64(r.UserID),
			TableId:     int64(r.TableID),
			GuestsCount: int32(r.GuestsCount),
			ReservedAt:  r.ReservedAt.Format(time.RFC3339),
			Status:      r.Status,
		})
	}

	return &pb.GetReservationsResponse{
		Reservations: res,
	}, nil
}

func (h *ReservationHandler) GetReservation(ctx context.Context, req *pb.GetReservationRequest) (*pb.Reservation, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	id, err := strconv.Atoi(req.Id)
	if err != nil {
		return nil, errors.New("invalid id")
	}

	r, err := h.service.GetReservation(userID, uint(id))
	if err != nil {
		return nil, err
	}

	return &pb.Reservation{
		Id:          req.Id,
		UserId:      int64(r.UserID),
		TableId:     int64(r.TableID),
		GuestsCount: int32(r.GuestsCount),
		ReservedAt:  r.ReservedAt.Format(time.RFC3339),
		Status:      r.Status,
	}, nil
}

func (h *ReservationHandler) ConfirmReservation(ctx context.Context, req *pb.ConfirmReservationRequest) (*pb.MessageResponse, error) {
	adminID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	id, err := strconv.Atoi(req.Id)
	if err != nil {
		return nil, errors.New("invalid id")
	}

	err = h.service.ConfirmReservation(adminID, uint(id))
	if err != nil {
		return nil, err
	}

	return &pb.MessageResponse{Message: "reservation confirmed"}, nil
}

func (h *ReservationHandler) UpdateReservationStatus(ctx context.Context, req *pb.UpdateReservationStatusRequest) (*pb.MessageResponse, error) {
	adminID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	id, err := strconv.Atoi(req.Id)
	if err != nil {
		return nil, errors.New("invalid reservation id")
	}

	err = h.service.UpdateReservationStatus(
		adminID,
		uint(id),
		req.Status,
	)
	if err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "reservation status updated successfully",
	}, nil
}

func (h *ReservationHandler) CancelReservation(ctx context.Context, req *pb.CancelReservationRequest) (*pb.MessageResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	id, err := strconv.Atoi(req.Id)
	if err != nil {
		return nil, errors.New("invalid id")
	}

	err = h.service.CancelReservation(userID, uint(id))
	if err != nil {
		return nil, err
	}

	return &pb.MessageResponse{Message: "reservation cancelled"}, nil
}

func (h *ReservationHandler) DeleteReservation(ctx context.Context, req *pb.DeleteReservationRequest) (*pb.MessageResponse, error) {
	adminID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	id, err := strconv.Atoi(req.Id)
	if err != nil {
		return nil, errors.New("invalid id")
	}

	err = h.service.DeleteReservation(adminID, uint(id))
	if err != nil {
		return nil, err
	}

	return &pb.MessageResponse{Message: "reservation deleted"}, nil
}

func (h *ReservationHandler) GetReservationsByUser(ctx context.Context, req *pb.GetReservationsByUserRequest) (*pb.GetReservationsResponse, error) {
	adminID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	userID := uint(req.UserId)

	data, err := h.service.GetReservationsByUser(adminID, userID)
	if err != nil {
		return nil, err
	}

	var reservations []*pb.Reservation

	for _, r := range data {
		reservations = append(reservations, &pb.Reservation{
			Id:          strconv.Itoa(int(r.ID)),
			UserId:      int64(r.UserID),
			TableId:     int64(r.TableID),
			GuestsCount: int32(r.GuestsCount),
			ReservedAt:  r.ReservedAt.Format(time.RFC3339),
			Status:      r.Status,
		})
	}

	return &pb.GetReservationsResponse{
		Reservations: reservations,
	}, nil
}

func (h *ReservationHandler) ExtendReservation(ctx context.Context, req *pb.ExtendReservationRequest) (*pb.MessageResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	newTime, err := time.Parse(time.RFC3339, req.NewTime)
	if err != nil {
		return nil, errors.New("invalid datetime")
	}

	id, err := strconv.Atoi(req.Id)
	if err != nil {
		return nil, errors.New("invalid id")
	}

	err = h.service.ExtendReservation(userID, uint(id), newTime)
	if err != nil {
		return nil, err
	}

	return &pb.MessageResponse{Message: "reservation extended"}, nil
}

func (h *ReservationHandler) GetReservationStats(ctx context.Context, req *pb.Empty) (*pb.ReservationStatsResponse, error) {
	adminID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	stats, err := h.service.GetReservationStats(adminID)
	if err != nil {
		return nil, err
	}

	return &pb.ReservationStatsResponse{
		TotalReservations: int32(stats.TotalReservations),
		Pending:           int32(stats.Pending),
		Confirmed:         int32(stats.Confirmed),
		Cancelled:         int32(stats.Cancelled),
	}, nil
}
