package service

import (
	"common/logger"
	"logicserver/dao"
	"logicserver/model"
)

// CategoryService 处理与类别相关的业务逻辑
type CategoryService struct {
	categoryDao *dao.CategoryDAO
}

// NewCategoryService 创建一个新的 CategoryService 实例
func NewCategoryService(categoryDao *dao.CategoryDAO) *CategoryService {
	return &CategoryService{
		categoryDao: categoryDao,
	}
}

// CreateCategory 创建一个新的类别
func (s *CategoryService) CreateCategory(name string, description string) (*model.Category, error) {
	category := &model.Category{
		Name:        name,
		Description: &description,
	}

	err := s.categoryDao.CreateCategory(name, description)
	if err != nil {
		logger.Debugf("创建类别失败: %v", err)
		return nil, err
	}

	return category, nil
}

// GetCategories 获取所有类别
func (s *CategoryService) GetCategories() ([]*model.Category, error) {
	logger.Debugf("获取类别列表请求到达category_service")
	categories, err := s.categoryDao.GetCategories()
	if err != nil {
		logger.Debugf("获取类别列表失败: %v", err)
		return nil, err
	}

	return categories, nil
}

// DeleteCategory 删除指定类别
func (s *CategoryService) DeleteCategory(categoryID int32) error {
	err := s.categoryDao.DeleteCategory(categoryID)
	if err != nil {
		logger.Debugf("删除类别失败: %v", err)
		return err
	}

	return nil
}
