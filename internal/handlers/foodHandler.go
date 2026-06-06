package handlers

import (
	"context"
	"errors"
	"fmt"
	pb "restaurant_manager/gen/food"
	"restaurant_manager/internal/helper"
	"restaurant_manager/internal/models"
	"restaurant_manager/internal/schemas"
	"restaurant_manager/internal/services"
	"strconv"
)

type FoodHandler struct {
	pb.UnimplementedFoodServiceServer
	service services.FoodService
}

func NewFoodHandler(s services.FoodService) *FoodHandler {
	return &FoodHandler{service: s}
}

func (h *FoodHandler) CreateFood(ctx context.Context, req *pb.FoodRequest) (*pb.MessageResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	path, err := helper.SaveImageBytes(req.Image, "uploads")
	if err != nil {
		return nil, err
	}

	food := models.Food{
		CategoryID:  uint(req.CategoryId),
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		ImageURL:    path,
	}

	if err := h.service.CreateFood(userID, &food); err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "food created successfully",
	}, nil
}

func (h *FoodHandler) GetFoods(ctx context.Context, req *pb.GetFoodRequest) (*pb.GetFoodResponse, error) {
	foodData, err := h.service.GetFoods(int(req.Limit), int(req.Page))
	if err != nil {
		return nil, err
	}

	var pbFood []*pb.Food
	for _, f := range foodData {
		pbFood = append(pbFood, &pb.Food{
			Id:           fmt.Sprintf("%d", f.ID),
			CategoryId:   int64(f.CategoryID),
			Name:         f.Name,
			Description:  f.Description,
			Price:        f.Price,
			ImageUrl:     f.ImageURL,
			IsAvailable:  f.IsAvailable,
			CategoryName: f.Category.Name,
		})
	}

	return &pb.GetFoodResponse{
		Foods: pbFood,
	}, nil
}

func (h *FoodHandler) GetFoodsAdmin(ctx context.Context, req *pb.Empty) (*pb.GetFoodResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	foodData, err := h.service.GetFoodsAdmin(userID)
	if err != nil {
		return nil, err
	}

	var pbFood []*pb.Food
	for _, f := range foodData {
		pbFood = append(pbFood, &pb.Food{
			Id:           fmt.Sprintf("%d", f.ID),
			CategoryId:   int64(f.CategoryID),
			Name:         f.Name,
			Description:  f.Description,
			Price:        f.Price,
			ImageUrl:     f.ImageURL,
			IsAvailable:  f.IsAvailable,
			CategoryName: f.Category.Name,
		})
	}

	return &pb.GetFoodResponse{
		Foods: pbFood,
	}, nil
}

func (h *FoodHandler) GetFoodSearch(ctx context.Context, req *pb.GetFoodSearchRequest) (*pb.GetFoodResponse, error) {
	foodData, err := h.service.GetFoodSearch(req.Name, uint(req.CategoryId), req.MinPrice, req.MaxPrice)
	if err != nil {
		return nil, err
	}

	var pbFood []*pb.Food
	for _, f := range foodData {
		pbFood = append(pbFood, &pb.Food{
			Id:           fmt.Sprintf("%d", f.ID),
			CategoryId:   int64(f.CategoryID),
			Name:         f.Name,
			Description:  f.Description,
			Price:        f.Price,
			ImageUrl:     f.ImageURL,
			IsAvailable:  f.IsAvailable,
			CategoryName: f.Category.Name,
		})
	}

	return &pb.GetFoodResponse{
		Foods: pbFood,
	}, nil
}

func (h *FoodHandler) UpdateFood(ctx context.Context, req *pb.UpdateFoodRequest) (*pb.MessageResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	foodID, err := strconv.ParseUint(req.Id, 10, 64)
	if err != nil {
		return nil, errors.New("invalid food id")
	}

	data := schemas.UpdateFood{}

	if req.CategoryId != nil {
		v := uint(*req.CategoryId)
		data.CategoryID = &v
	}

	if req.Name != nil {
		data.Name = req.Name
	}

	if req.Description != nil {
		data.Description = req.Description
	}

	if req.Price != nil {
		data.Price = req.Price
	}

	if req.Image != nil {
		var imagePath *string

		if len(req.Image) > 0 {
			path, err := helper.SaveImageBytes(req.Image, "uploads")
			if err != nil {
				return nil, err
			}
			imagePath = &path
		}

		data.ImagePath = imagePath
	}

	if req.IsAvailable != nil {
		data.IsAvailable = req.IsAvailable
	}

	if err := h.service.UpdateFood(userID, uint(foodID), &data); err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "food updated successfully",
	}, nil
}

func (h *FoodHandler) DeleteFood(ctx context.Context, req *pb.DeleteFoodRequest) (*pb.MessageResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	foodID64, err := strconv.ParseUint(req.Id, 10, 64)
	if err != nil {
		return nil, errors.New(
			"invalid user id format, must be a number",
		)
	}
	foodID := uint(foodID64)

	if err := h.service.DeleteFood(userID, foodID); err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "food deleted successfully",
	}, nil
}
