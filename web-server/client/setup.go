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

	// 获取数据库配置信息
	gRPCHost := os.Getenv("GRPC_HOST")
	gRPCPort := os.Getenv("GRPC_PORT")

	// 建立gRPC客户端连接
	conn, err := grpc.NewClient(fmt.Sprintf("%s:%s", gRPCHost, gRPCPort), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Fatalf("连接gRPC服务端失败： %v", err)
	}
	logger.Infof("成功连接到gRPC服务端，地址： %s:%s", gRPCHost, gRPCPort)

	return conn
}
