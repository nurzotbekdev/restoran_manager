package handlers

import (
	"context"
	"errors"
	pb "restaurant_manager/gen/user"
	"restaurant_manager/internal/models"
	"restaurant_manager/internal/schemas"
	"restaurant_manager/internal/services"
	"strconv"
	"strings"

	"google.golang.org/grpc/metadata"
)

type UserHandler struct {
	pb.UnimplementedUserServiceServer
	service services.UserService
}

func NewUserHandler(s services.UserService) *UserHandler {
	return &UserHandler{service: s}
}

func (h *UserHandler) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.MessageResponse, error) {
	user := models.User{
		Name:     req.Name,
		Surname:  req.Surname,
		Email:    req.Email,
		Password: req.Password,
	}

	if err := h.service.Register(&user); err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "user successfully registered",
	}, nil
}

func (h *UserHandler) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	accessToken, refreshToken, err := h.service.Login(req.Email, req.Password)
	if err != nil {
		return nil, err
	}

	return &pb.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (h *UserHandler) RefreshToken(ctx context.Context, req *pb.RefreshRequest) (*pb.RefreshResponse, error) {
	accessToken, err := h.service.RefreshToken(req.RefreshToken)
	if err != nil {
		return nil, err
	}

	return &pb.RefreshResponse{
		AccessToken: accessToken,
	}, nil

}

func (h *UserHandler) MyProfile(ctx context.Context, req *pb.Empty) (*pb.UserResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	user, err := h.service.MyProfile(userID)
	if err != nil {
		return nil, err
	}

	return &pb.UserResponse{
		Id:      strconv.Itoa(int(user.ID)),
		Name:    user.Name,
		Surname: user.Surname,
		Email:   user.Email,
		Role:    user.Role,
	}, nil
}

func (h *UserHandler) UpdateProfile(ctx context.Context, req *pb.UpdateProfileRequest) (*pb.MessageResponse, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	data := schemas.UserUpdate{}

	if req.Name != nil {
		data.Name = req.Name
	}

	if req.Surname != nil {
		data.Surname = req.Surname
	}

	if req.Email != nil {
		data.Email = req.Email
	}

	if req.Password != nil {
		data.Password = req.Password
	}

	if err := h.service.EditeProfile(userID, &data); err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "profile updated successfully",
	}, nil
}

func (h *UserHandler) Logout(ctx context.Context, req *pb.LogoutRequest) (*pb.MessageResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	authHeader := md["authorization"][0]

	accessToken := strings.TrimPrefix(authHeader, "Bearer ")

	err := h.service.Logout(req.RefreshToken, accessToken)
	if err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "logout successful",
	}, nil
}

func (h *UserHandler) UpdateRole(ctx context.Context, req *pb.UpdateRoleRequest) (*pb.MessageResponse, error) {
	adminID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return nil, errors.New("unauthorized")
	}

	userID64, err := strconv.ParseUint(req.UserId, 10, 64)
	if err != nil {
		return nil, errors.New(
			"invalid user id format, must be a number",
		)
	}
	userID := uint(userID64)

	if err := h.service.EditRole(adminID, userID, req.Role); err != nil {
		return nil, err
	}

	return &pb.MessageResponse{
		Message: "user role updated successfully",
	}, nil
}
