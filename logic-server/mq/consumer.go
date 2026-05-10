package mq

import (
	"common/logger"
	"context"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// MessageHandler 消息处理函数类型
type MessageHandler func(ctx context.Context, body []byte) error

// Consumer 消息消费者
type Consumer struct {
	queueName string
	handler   MessageHandler
}

// NewConsumer 创建消息消费者
func NewConsumer(queueName string, handler MessageHandler) *Consumer {
	return &Consumer{
		queueName: queueName,
		handler:   handler,
	}
}

// Start 启动消费者（阻塞式，应在 goroutine 中调用）
func (c *Consumer) Start(ctx context.Context) error {
	ch, err := GetChannel()
	if err != nil {
		return fmt.Errorf("获取 Channel 失败: %w", err)
	}

	// 开始消费消息
	msgs, err := ch.Consume(
		c.queueName, // queue
		"",          // consumer tag（自动生成）
		false,       // auto-ack（手动确认）
		false,       // exclusive
		false,       // no-local
		false,       // no-wait
		nil,         // args
	)
	if err != nil {
		return fmt.Errorf("开始消费失败: %w", err)
	}

	logger.Infof("消费者已启动: queue=%s", c.queueName)

	// 处理消息
	for {
		select {
		case <-ctx.Done():
			logger.Infof("消费者停止: queue=%s", c.queueName)
			return nil
		case msg, ok := <-msgs:
			if !ok {
				logger.Warnf("消息通道已关闭: queue=%s", c.queueName)
				return fmt.Errorf("消息通道已关闭")
			}
			c.handleMessage(ctx, msg)
		}
	}
}

// handleMessage 处理单条消息（带重试和错误处理）
func (c *Consumer) handleMessage(ctx context.Context, msg amqp.Delivery) {
	logger.Debugf("收到消息: queue=%s, message_id=%s", c.queueName, msg.MessageId)

	// 设置处理超时
	handlerCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// 调用业务处理函数
	err := c.handler(handlerCtx, msg.Body)
	if err != nil {
		logger.Errorf("处理消息失败: queue=%s, error=%v", c.queueName, err)

		// 检查重试次数
		retryCount := getRetryCount(msg)
		maxRetries := 5 // 最大重试次数设置为5次

		if retryCount < maxRetries {
			// 手动重新发布消息（增加重试计数）
			logger.Warnf("消息将重新入队: queue=%s, retry=%d/%d", c.queueName, retryCount+1, maxRetries)
			if err := c.republishMessage(msg, retryCount+1); err != nil {
				logger.Errorf("重新发布消息失败: %v", err)
				// 重新发布失败，直接 Nack 让 RabbitMQ 处理
				msg.Nack(false, true)
			} else {
				// 重新发布成功，确认原消息
				msg.Ack(false)
			}
		} else {
			// 超过重试次数，拒绝消息（进入死信队列）
			logger.Errorf("消息超过最大重试次数(%d次)，进入死信队列等待人工处理: queue=%s", maxRetries, c.queueName)
			msg.Nack(false, false) // requeue=false
		}
		return
	}

	// 处理成功，确认消息
	msg.Ack(false)
	logger.Debugf("消息处理成功: queue=%s, message_id=%s", c.queueName, msg.MessageId)
}

// republishMessage 重新发布消息到队列（增加重试计数）
func (c *Consumer) republishMessage(msg amqp.Delivery, retryCount int) error {
	ch, err := GetChannel()
	if err != nil {
		return fmt.Errorf("获取 Channel 失败: %w", err)
	}

	// 复制原消息的 headers
	headers := amqp.Table{}
	if msg.Headers != nil {
		for k, v := range msg.Headers {
			headers[k] = v
		}
	}
	// 更新重试计数
	headers["x-retry-count"] = retryCount

	// 重新发布消息到队列
	err = ch.Publish(
		"",          // exchange（直接发送到队列）
		c.queueName, // routing key（队列名）
		false,       // mandatory
		false,       // immediate
		amqp.Publishing{
			ContentType:  msg.ContentType,
			Body:         msg.Body,
			DeliveryMode: amqp.Persistent, // 持久化
			MessageId:    msg.MessageId,
			Headers:      headers,
		},
	)
	if err != nil {
		return fmt.Errorf("发布消息失败: %w", err)
	}

	return nil
}

// getRetryCount 从消息头获取重试次数
func getRetryCount(msg amqp.Delivery) int {
	if msg.Headers == nil {
		return 0
	}
	// 尝试多种类型（RabbitMQ 可能返回不同类型）
	switch v := msg.Headers["x-retry-count"].(type) {
	case int:
		return v
	case int32:
		return int(v)
	case int64:
		return int(v)
	default:
		return 0
	}
}
