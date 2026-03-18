package dto

import "time"

// CreateOrderRequest 创建订单请求参数
type CreateOrderRequest struct {
	CourseID int     `json:"course_id" binding:"required"`
	Duration int     `json:"duration" binding:"required"`
	Amount   float64 `json:"amount" binding:"required"`
}

// CreateOrderResponse 创建订单响应参数
type CreateOrderResponse struct {
	OrderNumber string `json:"order_number"`
}

// PayOrderRequest 支付订单请求参数
type PayOrderRequest struct {
	OrderNumber string `json:"order_number" binding:"required"`
}

// GetOrderDetailResponse 获取订单详情响应参数
type GetOrderDetailResponse struct {
	UserId      int32     `json:"user_id"`
	UserName    string    `json:"user_name"`
	UserEmail   string    `json:"user_email"`
	CourseId    int32     `json:"course_id"`
	CourseTitle string    `json:"course_title"`
	Duration    int32     `json:"duration"`
	Amount      float64   `json:"amount"`
	Status      int32     `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}
