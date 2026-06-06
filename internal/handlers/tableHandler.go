package handlers

import (
	"context"
	"errors"
	"fmt"
	pb "restaurant_manager/gen/table"
	"restaurant_manager/internal/models"
	"restaurant_manager/internal/schemas"
	"restaurant_manager/internal/services"
	"strconv"
)

type TableHandler struct {
	pb.UnimplementedTableServiceServer
	service services.TableService
}

func NewTableHandler(s services.TableService) *TableHandler {
	return &TableHandler{service: s}
}

func (h *TableHandler) CreateTable(ctx context.Context, req *pb.TableRequest) (*pb.MessageResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	table := models.Table{
		Number:   int64(req.Number),
		Capacity: int64(req.Capacity),
	}

	if err := h.service.CreateTable(userID, &table); err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "table created successfully",
	}, nil
}

func (h *TableHandler) GetTables(ctx context.Context, req *pb.Empty) (*pb.GetTableResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	tableData, err := h.service.GetTables(userID)
	if err != nil {
		return nil, err
	}

	var pbTable []*pb.Table
	for _, t := range tableData {
		pbTable = append(pbTable, &pb.Table{
			Id:       fmt.Sprintf("%d", t.ID),
			Number:   int64(t.Number),
			Capacity: int64(t.Number),
			Status:   t.Status,
		})
	}

	return &pb.GetTableResponse{
		Tables: pbTable,
	}, nil
}

func (h *TableHandler) GetAvailableTables(ctx context.Context, req *pb.Empty) (*pb.GetTableResponse, error) {
	tableData, err := h.service.GetAvailableTables()
	if err != nil {
		return nil, err
	}

	var pbTable []*pb.Table
	for _, t := range tableData {
		pbTable = append(pbTable, &pb.Table{
			Id:       fmt.Sprintf("%d", t.ID),
			Number:   int64(t.Number),
			Capacity: int64(t.Number),
			Status:   t.Status,
		})
	}

	return &pb.GetTableResponse{
		Tables: pbTable,
	}, nil
}

func (h *TableHandler) UpdateTable(ctx context.Context, req *pb.UpdateTableRequest) (*pb.MessageResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	tableID64, err := strconv.ParseUint(req.Id, 10, 64)
	if err != nil {
		return nil, errors.New(
			"invalid user id format, must be a number",
		)
	}
	tableID := uint(tableID64)

	data := schemas.UpdateTable{}
	if req.Number != nil {
		data.Number = req.Number
	}

	if req.Capacity != nil {
		data.Capacity = req.Capacity
	}

	if req.Status != nil {
		data.Status = req.Status
	}

	if err := h.service.UpdateTable(userID, tableID, data); err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "table updated successfully",
	}, nil
}

func (h *TableHandler) DeleteTable(ctx context.Context, req *pb.DeleteTableRequest) (*pb.MessageResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	tableID64, err := strconv.ParseUint(req.Id, 10, 64)
	if err != nil {
		return nil, errors.New(
			"invalid user id format, must be a number",
		)
	}
	tableID := uint(tableID64)

	if err := h.service.DeleteTable(userID, tableID); err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "table deleted successfully",
	}, nil
}
