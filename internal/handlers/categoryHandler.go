package handlers

import (
	"context"
	"errors"
	"fmt"
	pb "restaurant_manager/gen/category"
	"restaurant_manager/internal/models"
	"restaurant_manager/internal/services"
	"strconv"
)

type CategoryHandler struct {
	pb.UnsafeCategoryServiceServer
	service services.CategoryService
}

func NewCategoryHandler(s services.CategoryService) *CategoryHandler {
	return &CategoryHandler{service: s}
}

func (h *CategoryHandler) CreateCategory(ctx context.Context, req *pb.CategoryRequest) (*pb.MessageResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	category := models.Category{
		Name: req.Name,
	}

	if err := h.service.CreateCategory(userID, &category); err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "category created successfully",
	}, nil
}

func (h *CategoryHandler) GetCategories(ctx context.Context, req *pb.Empty) (*pb.CategoryResponse, error) {
	categoryData, err := h.service.GetCategories()
	if err != nil {
		return nil, err
	}

	var pbCategory []*pb.Category
	for _, c := range categoryData {
		pbCategory = append(pbCategory, &pb.Category{
			Id:   fmt.Sprintf("%d", c.ID),
			Name: c.Name,
		})
	}

	return &pb.CategoryResponse{
		Categories: pbCategory,
	}, nil
}

func (h *CategoryHandler) UpdateCategory(ctx context.Context, req *pb.UpdateCategoryRequest) (*pb.MessageResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	categoryID64, err := strconv.ParseUint(req.Id, 10, 64)
	if err != nil {
		return nil, errors.New(
			"invalid user id format, must be a number",
		)
	}
	categoryID := uint(categoryID64)

	if err := h.service.UpdateCategory(userID, categoryID, req.Name); err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "category updated successfully",
	}, nil
}

func (h *CategoryHandler) DeleteCategory(ctx context.Context, req *pb.DeleteCategoryRequest) (*pb.MessageResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	categoryID64, err := strconv.ParseUint(req.Id, 10, 64)
	if err != nil {
		return nil, errors.New(
			"invalid user id format, must be a number",
		)
	}
	categoryID := uint(categoryID64)

	if err := h.service.DeleteCategory(userID, categoryID); err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "category deleted successfully",
	}, nil
}
