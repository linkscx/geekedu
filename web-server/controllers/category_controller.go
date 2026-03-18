package controllers

import (
	"common/logger"
	"strconv"
	"webserver/client"
	"webserver/dto"
	"webserver/utils"

	"github.com/gin-gonic/gin"
)

// CategoryController 分类控制器
type CategoryController struct {
	categoryClient *client.CategoryClient
}

// NewCategoryController 创建分类控制器实例
func NewCategoryController(categoryClient *client.CategoryClient) *CategoryController {
	return &CategoryController{
		categoryClient: categoryClient,
	}
}

// GetCategories 获取分类列表
func (cc *CategoryController) GetCategories(c *gin.Context) {
	logger.Debugln("获取分类列表请求到达category_controller")
	// 调用 CategoryClient 获取分类列表
	categories, err := cc.categoryClient.GetCategories(c.Request.Context())
	if err != nil {
		logger.Debugf("分类列表获取失败: %v", err)
		utils.InternalError(c, "分类列表获取失败")
		return
	}

	utils.Success(c, categories)
}

// 创建分类
func (cc *CategoryController) CreateCategory(c *gin.Context) {
	var req dto.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Debugf("请求参数绑定失败: %v", err)
		utils.ParamError(c, "请求参数错误")
		return
	}

	// 调用 CategoryClient 创建分类
	_, err := cc.categoryClient.CreateCategory(c.Request.Context(), &req)
	if err != nil {
		logger.Debugf("分类创建失败: %v", err)
		utils.InternalError(c, "分类创建失败")
		return
	}

	utils.SuccessWithMsg(c, "分类创建成功", nil)
}

// DeleteCategory 删除分类
func (cc *CategoryController) DeleteCategory(c *gin.Context) {
	// 从请求参数中获取分类ID
	categoryID := c.Param("id")
	if categoryID == "" {
		logger.Debug("分类ID不能为空")
		utils.ParamError(c, "分类ID不能为空")
		return
	}

	// 转换分类ID为整数
	categoryIDInt, err := strconv.ParseInt(categoryID, 10, 32)
	if err != nil {
		logger.Debugf("分类ID转换失败: %v", err)
		utils.ParamError(c, "分类ID格式错误")
		return
	}

	// 调用 CategoryClient 删除分类
	_, err = cc.categoryClient.DeleteCategory(c.Request.Context(), int32(categoryIDInt))
	if err != nil {
		logger.Debugf("分类删除失败: %v", err)
		utils.InternalError(c, "分类删除失败")
		return
	}

	utils.SuccessWithMsg(c, "分类删除成功", nil)
}
