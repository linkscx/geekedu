package dao

import (
	"common/logger"
	"errors"
	"logicserver/model"

	"gorm.io/gorm"
)

type CategoryDAO struct {
	db *gorm.DB
}

// NewCategoryDAO 创建 CategoryDAO 实例
func NewCategoryDAO(db *gorm.DB) *CategoryDAO {
	return &CategoryDAO{db: db}
}

// GetCategories 获取所有分类
func (dao *CategoryDAO) GetCategories() ([]*model.Category, error) {
	var categories []*model.Category
	err := dao.db.Find(&categories).Error
	if err != nil {
		logger.Debugf("获取分类失败: %v", err)
		return nil, err
	}
	return categories, nil
}

// CreateCategory 创建新分类
func (dao *CategoryDAO) CreateCategory(name string, description string) error {
	// 检查分类是否已存在
	var existingCategory model.Category
	err := dao.db.Where("name = ?", name).First(&existingCategory).Error
	if err == nil && existingCategory.ID != 0 {
		logger.Debugf("分类已存在: %s", name)
		return errors.New("分类已存在")
	}

	category := &model.Category{
		Name:        name,
		Description: &description,
	}
	err = dao.db.Create(category).Error
	if err != nil {
		logger.Debugf("创建分类失败: %v", err)
		return err
	}
	return nil
}

// DeleteCategory 删除分类
func (dao *CategoryDAO) DeleteCategory(id int32) error {
	err := dao.db.Delete(&model.Category{}, id).Error
	if err != nil {
		logger.Debugf("删除分类失败: %v", err)
		return err
	}
	return nil
}
