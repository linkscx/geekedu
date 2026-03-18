package dto

type Category struct {
	ID          int32  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// CreateCategoryRequest 创建分类请求
type CreateCategoryRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

// DeleteCategoryRequest 删除分类请求
type DeleteCategoryRequest struct {
	ID int32 `json:"id" binding:"required"`
}

