package main

import (
	"log"
	"net"

	"google.golang.org/grpc"

	"restaurant_manager/config"
	"restaurant_manager/internal/handlers"
	"restaurant_manager/internal/services"

	pbCategory "restaurant_manager/gen/category"
	pbFood "restaurant_manager/gen/food"
	pbOrder "restaurant_manager/gen/order"
	pbOrderItem "restaurant_manager/gen/order_item"
	pbPayment "restaurant_manager/gen/payment"
	pbReservation "restaurant_manager/gen/reservation"
	pbTable "restaurant_manager/gen/table"
	pbUser "restaurant_manager/gen/user"
)

func main() {
	config.DatabaseConfig()
	config.EnvConfig()
	config.MigrateConfig()
	config.RedisConfig()

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal("failed to listen:", err)
	}

	grpcServer := grpc.NewServer()

	orderService := services.NewOrderService()
	orderItemService := services.NewOrderItemService()
	paymentService := services.NewPaymentService()
	reservationService := services.NewReservationService()
	userService := services.NewUserService()
	foodService := services.NewFoodService()
	categoryService := services.NewCategoryService()
	tableService := services.NewTableService()

	orderHandler := handlers.NewOrderHandler(orderService)
	orderItemHandler := handlers.NewOrderItemHandler(orderItemService)
	paymentHandler := handlers.NewPaymentHandler(paymentService)
	reservationHandler := handlers.NewReservationHandler(reservationService)
	userHandler := handlers.NewUserHandler(userService)
	foodHandler := handlers.NewFoodHandler(foodService)
	categoryHandler := handlers.NewCategoryHandler(categoryService)
	tableHandler := handlers.NewTableHandler(tableService)

	pbOrder.RegisterOrderServiceServer(grpcServer, orderHandler)
	pbOrderItem.RegisterOrderItemServiceServer(grpcServer, orderItemHandler)
	pbPayment.RegisterPaymentServiceServer(grpcServer, paymentHandler)
	pbReservation.RegisterReservationServiceServer(grpcServer, reservationHandler)
	pbUser.RegisterUserServiceServer(grpcServer, userHandler)
	pbFood.RegisterFoodServiceServer(grpcServer, foodHandler)
	pbCategory.RegisterCategoryServiceServer(grpcServer, categoryHandler)
	pbTable.RegisterTableServiceServer(grpcServer, tableHandler)

	log.Println("gRPC server running on :50051")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal("failed to serve:", err)
	}
}
