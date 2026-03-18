package client

import (
	"common/logger"
	"context"
	category_pb "proto/category"
	"webserver/dto"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
)

type CategoryClient struct {
	client category_pb.CategoryServiceClient
	conn   *grpc.ClientConn
}

// NewCategoryClient 创建 CategoryClient 实例
func NewCategoryClient(conn *grpc.ClientConn) *CategoryClient {
	grpcClient := category_pb.NewCategoryServiceClient(conn)
	return &CategoryClient{
		client: grpcClient,
		conn:   conn,
	}
}

// GetCategories 获取分类列表
func (cc *CategoryClient) GetCategories(ctx context.Context) (
	[]dto.Category, error) {
	resp, err := cc.client.GetCategories(ctx, &emptypb.Empty{})
	if err != nil {
		logger.Debugf("获取分类列表失败: %v", err)
		return nil, err
	}
	var categories []dto.Category
	for _, c := range resp.Categories {
		categories = append(categories, dto.Category{
			ID:          c.Id,
			Name:        c.Name,
			Description: c.Description,
		})
	}
	return categories, nil
}

// CreateCategory 创建分类
func (cc *CategoryClient) CreateCategory(ctx context.Context,
	r *dto.CreateCategoryRequest) (bool, error) {
	// 构造请求
	req := &category_pb.CreateCategoryRequest{
		Name:        r.Name,
		Description: r.Description,
	}

	// 调用 gRPC 方法
	resp, err := cc.client.CreateCategory(ctx, req)
	if err != nil {
		logger.Debugf("创建分类失败: %v", err)
		return false, err
	}
	return resp.Success, nil
}

// DeleteCategory 删除分类
func (cc *CategoryClient) DeleteCategory(ctx context.Context, id int32) (bool, error) {
	// 构造请求
	req := &category_pb.DeleteCategoryRequest{Id: id}

	// 调用 gRPC 方法
	resp, err := cc.client.DeleteCategory(ctx, req)
	if err != nil {
		logger.Debugf("删除分类失败: %v", err)
		return false, err
	}
	return resp.Success, nil
}
