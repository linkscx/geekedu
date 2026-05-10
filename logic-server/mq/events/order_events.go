package events

import "time"

// OrderPaidEvent 订单支付成功事件
type OrderPaidEvent struct {
	EventID     string    `json:"event_id"`      // 事件唯一ID（用于幂等性）
	OrderNumber string    `json:"order_number"`  // 订单号
	UserID      int32     `json:"user_id"`       // 用户ID
	CourseID    int32     `json:"course_id"`     // 课程ID
	Amount      float64   `json:"amount"`        // 支付金额
	Duration    int32     `json:"duration"`      // 购买时长（月数）
	PaidAt      time.Time `json:"paid_at"`       // 支付时间
	UserEmail   string    `json:"user_email"`    // 用户邮箱（用于发送邮件）
	CourseName  string    `json:"course_name"`   // 课程名称
}

// OrderCancelledEvent 订单取消事件
type OrderCancelledEvent struct {
	EventID     string    `json:"event_id"`
	OrderNumber string    `json:"order_number"`
	UserID      int32     `json:"user_id"`
	Reason      string    `json:"reason"`
	CancelledAt time.Time `json:"cancelled_at"`
}
