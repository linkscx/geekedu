package server

import (
	"common/logger"
	"context"
	"logicserver/service"
	category_pb "proto/category"

	"github.com/golang/protobuf/ptypes/empty"
)

// CategoryServer 实现类别相关的 gRPC 服务
type CategoryServer struct {
	categoryService *service.CategoryService
	category_pb.UnimplementedCategoryServiceServer
}

// NewCategoryServer 创建一个新的 CategoryServer 实例
func NewCategoryServer(categoryService *service.CategoryService) *CategoryServer {
	return &CategoryServer{
		categoryService: categoryService,
	}
}

// CreateCategory 处理创建类别的 gRPC 请求
func (s *CategoryServer) CreateCategory(ctx context.Context, req *category_pb.CreateCategoryRequest) (
	*category_pb.CreateCategoryResponse, error) {
	_, err := s.categoryService.CreateCategory(req.GetName(), req.GetDescription())
	if err != nil {
		logger.Debugf("创建类别失败: %v", err)
		return nil, err
	}

	return &category_pb.CreateCategoryResponse{
		Success: true,
	}, nil
}

// GetCategories 处理获取类别列表的 gRPC 请求
func (s *CategoryServer) GetCategories(ctx context.Context, req *empty.Empty) (
	*category_pb.GetCategoriesResponse, error) {
	categories, err := s.categoryService.GetCategories()
	if err != nil {
		logger.Debugf("获取类别列表失败: %v", err)
		return nil, err
	}

	var pbCategories []*category_pb.Category
	for _, category := range categories {
		var description string
		if category.Description != nil {
			description = *category.Description
		}
		pbCategory := &category_pb.Category{
			Id:          category.ID,
			Name:        category.Name,
			Description: description,
		}
		pbCategories = append(pbCategories, pbCategory)
	}

	return &category_pb.GetCategoriesResponse{
		Categories: pbCategories,
	}, nil
}

// DeleteCategory 处理删除类别的 gRPC 请求
func (s *CategoryServer) DeleteCategory(ctx context.Context, req *category_pb.DeleteCategoryRequest) (
	*category_pb.DeleteCategoryResponse, error) {
	err := s.categoryService.DeleteCategory(req.Id)
	if err != nil {
		logger.Debugf("删除类别失败: %v", err)
		return nil, err
	}

	return &category_pb.DeleteCategoryResponse{
		Success: true,
	}, nil
}
