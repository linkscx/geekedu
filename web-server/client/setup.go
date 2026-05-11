package client

import (
	"common/logger"
	"fmt"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// SetupGrpcClient 设置gRPC客户端连接
func SetupGrpcClient() *grpc.ClientConn {
	logger.Info("正在启动gRPC客户端...")

	// 获取gRPC配置信息，提供默认值
	gRPCHost := os.Getenv("GRPC_HOST")
	if gRPCHost == "" {
		gRPCHost = "localhost"
		logger.Warnf("GRPC_HOST 环境变量未设置，使用默认值: %s", gRPCHost)
	}

	gRPCPort := os.Getenv("GRPC_PORT")
	if gRPCPort == "" {
		gRPCPort = "8081"
		logger.Warnf("GRPC_PORT 环境变量未设置，使用默认值: %s", gRPCPort)
	}

	// 建立gRPC客户端连接
	addr := fmt.Sprintf("%s:%s", gRPCHost, gRPCPort)
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Fatalf("连接gRPC服务端失败，地址: %s, 错误: %v", addr, err)
	}
	logger.Infof("成功连接到gRPC服务端，地址: %s", addr)

	return conn
}
