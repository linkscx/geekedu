package handlers

import (
	"common/logger"
	"context"
	"encoding/json"
	"fmt"
	"logicserver/mq/events"
	"logicserver/service"
)

// OrderHandler 订单事件处理器
type OrderHandler struct {
	emailService *service.EmailService
}

// NewOrderHandler 创建订单事件处理器
func NewOrderHandler(emailService *service.EmailService) *OrderHandler {
	return &OrderHandler{
		emailService: emailService,
	}
}

// HandleOrderPaid 处理订单支付事件
func (h *OrderHandler) HandleOrderPaid(ctx context.Context, body []byte) error {
	var event events.OrderPaidEvent
	err := json.Unmarshal(body, &event)
	if err != nil {
		return fmt.Errorf("解析订单支付事件失败: %w", err)
	}

	logger.Infof("处理订单支付事件: order_number=%s, user_id=%d, course_id=%d",
		event.OrderNumber, event.UserID, event.CourseID)

	// 1. 发送支付确认邮件
	err = h.emailService.SendPaymentConfirmation(event.UserEmail, event.OrderNumber, event.Amount)
	if err != nil {
		logger.Errorf("发送支付确认邮件失败: %v", err)
		return err
	}

	// 2. 发送课程访问指南邮件
	err = h.emailService.SendCourseAccessGuide(event.UserEmail, event.CourseName)
	if err != nil {
		logger.Errorf("发送课程访问指南邮件失败: %v", err)
		// 课程访问指南发送失败不影响主流程，仅记录日志
	}

	// 3. 记录分析数据（预留）
	// h.analyticsService.TrackPurchase(event.UserID, event.CourseID, event.Amount)

	// 4. 生成发票（预留）
	// h.invoiceService.GenerateInvoice(event.OrderNumber)

	logger.Infof("订单支付事件处理完成: order_number=%s", event.OrderNumber)
	return nil
}
