package server

import (
	"common/logger"
	"fmt"
	"net"
	"os"
	category_pb "proto/category"
	course_pb "proto/course"
	order_pb "proto/order"
	question_pb "proto/question"
	user_pb "proto/user"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type AppDependencies interface {
	GetUserServer() *UserServer
	GetCourseServer() *CourseServer
	GetOrderServer() *OrderServer
	GetCategoryServer() *CategoryServer
	GetQuestionServer() *QuestionServer
}

// SetupGrpcServer 设置并启动gRPC服务器
func SetupGrpcServer(deps AppDependencies) {
	logger.Info("正在启动gRPC服务端...")

	// 获取数据库配置信息
	gRPCNetwork := os.Getenv("GRPC_NETWORK")
	gRPCHost := os.Getenv("GRPC_HOST")
	gRPCPort := os.Getenv("GRPC_PORT")

	// 监听TCP端口
	lis, err := net.Listen(gRPCNetwork, fmt.Sprintf("%s:%s", gRPCHost, gRPCPort))
	if err != nil {
		logger.Fatalf("监听gRPC端口失败： %v", err)
	}

	// 创建gRPC服务器实例
	grpcServerIns := grpc.NewServer()
	logger.Infof("gRPC服务端启动，监听地址: %s:%s", gRPCHost, gRPCPort)

	// 调试模式下, 启用反射服务，方便调试
	if os.Getenv("RUN_MODE") == "debug" {
		reflection.Register(grpcServerIns)
		logger.Debug("gRPC反射服务已启用")
	}

	// 注册User服务
	user_pb.RegisterUserServiceServer(grpcServerIns, deps.GetUserServer())
	// 注册Course服务
	course_pb.RegisterCourseServiceServer(grpcServerIns, deps.GetCourseServer())
	// 注册Order服务
	order_pb.RegisterOrderServiceServer(grpcServerIns, deps.GetOrderServer())
	// 注册Category服务
	category_pb.RegisterCategoryServiceServer(grpcServerIns, deps.GetCategoryServer())
	// 注册Question服务
	question_pb.RegisterQuestionServiceServer(grpcServerIns, deps.GetQuestionServer())

	// 启动gRPC服务器
	if err := grpcServerIns.Serve(lis); err != nil {
		logger.Fatalf("启动gRPC服务失败： %v", err)
	}
}
