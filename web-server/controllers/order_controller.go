package controllers

import (
	"common/logger"
	"context"
	"webserver/client"
	"webserver/dto"
	"webserver/utils"

	"github.com/gin-gonic/gin"
)

// OrderController 订单控制器
type OrderController struct {
	UserClient   *client.UserClient
	CourseClient *client.CourseClient
	OrderClient  *client.OrderClient
}

// NewOrderController 创建订单控制器
func NewOrderController(orderClient *client.OrderClient,
	userClient *client.UserClient, courseClient *client.CourseClient) *OrderController {
	return &OrderController{
		OrderClient:  orderClient,
		UserClient:   userClient,
		CourseClient: courseClient,
	}
}

// CreateOrder 创建订单
func (oc *OrderController) CreateOrder(c *gin.Context) {
	// 绑定参数
	var req dto.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, "无效的请求参数")
		return
	}

	// 将user_id设置到请求上下文中
	ctx := c.Request.Context()
	ctx = context.WithValue(ctx, "user_id", c.GetInt32("user_id"))
	c.Request = c.Request.WithContext(ctx)

	// 调用OrderClient创建订单
	orderNumber, err := oc.OrderClient.CreateOrder(ctx, &req)
	if err != nil {
		logger.Debugf("创建订单失败: %v", err)
		utils.InternalError(c, "创建订单失败")
		return
	}

	// 返回响应
	utils.SuccessWithMsg(c, "订单创建成功", &dto.CreateOrderResponse{
		OrderNumber: orderNumber,
	})
}

// PayOrder 支付订单
func (oc *OrderController) PayOrder(c *gin.Context) {
	// 绑定参数
	var req dto.PayOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, "无效的请求参数")
		return
	}

	// 调用orderClient支付订单
	err := oc.OrderClient.PayOrder(c.Request.Context(), &req)
	if err != nil {
		logger.Debugf("支付订单失败: %v", err)
		utils.BusinessError(c, "支付订单失败")
		return
	}

	// 返回响应
	utils.SuccessWithMsg(c, "支付订单成功", nil)
}

// GetOrderDetail 获取订单详情
func (oc *OrderController) GetOrderDetail(c *gin.Context) {
	// 绑定参数
	orderNumber := c.Param("order_number")

	// 调用orderClient获取订单详情
	orderDetail, err := oc.OrderClient.GetOrderDetail(c.Request.Context(), orderNumber)
	if err != nil {
		logger.Debugf("获取订单详情失败: %v", err)
		utils.BusinessError(c, "获取订单详情失败")
		return
	}

	// 调用userClient获取用户信息
	user, err := oc.UserClient.GetUserByID(c.Request.Context(), orderDetail.UserId)
	if err != nil {
		logger.Debugf("获取用户信息失败: %v", err)
		utils.BusinessError(c, "获取用户信息失败")
		return
	}
	orderDetail.UserName = user.Username
	orderDetail.UserEmail = user.Email

	// 调用courseClient获取课程信息
	course, err := oc.CourseClient.GetCourseByID(c.Request.Context(), orderDetail.CourseId)
	if err != nil {
		logger.Debugf("获取课程信息失败: %v", err)
		utils.BusinessError(c, "获取课程信息失败")
		return
	}
	orderDetail.CourseTitle = course.Title

	// 返回响应
	utils.SuccessWithMsg(c, "获取订单详情成功", orderDetail)
}
