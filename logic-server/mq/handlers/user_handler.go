package handlers

import (
	"common/logger"
	"context"
	"encoding/json"
	"fmt"
	"logicserver/mq/events"
	"logicserver/service"
)

// UserHandler 用户事件处理器
type UserHandler struct {
	emailService *service.EmailService
}

// NewUserHandler 创建用户事件处理器
func NewUserHandler(emailService *service.EmailService) *UserHandler {
	return &UserHandler{
		emailService: emailService,
	}
}

// HandleUserRegistered 处理用户注册事件
func (h *UserHandler) HandleUserRegistered(ctx context.Context, body []byte) error {
	var event events.UserRegisteredEvent
	err := json.Unmarshal(body, &event)
	if err != nil {
		return fmt.Errorf("解析用户注册事件失败: %w", err)
	}

	logger.Infof("处理用户注册事件: user_id=%d, email=%s", event.UserID, event.Email)

	// 1. 发送欢迎邮件
	err = h.emailService.SendWelcomeEmail(event.Email, event.Username)
	if err != nil {
		logger.Errorf("发送欢迎邮件失败: %v", err)
		return err
	}

	// 2. 初始化用户配置文件（预留）
	// h.userService.InitializeUserProfile(event.UserID)

	// 3. 赠送新用户优惠券（预留）
	// h.couponService.GrantNewUserCoupon(event.UserID)

	logger.Infof("用户注册事件处理完成: user_id=%d", event.UserID)
	return nil
}
