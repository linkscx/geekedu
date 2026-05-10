package mq

import (
	"common/logger"
	"context"
	"encoding/json"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Producer 消息发布者
type Producer struct {
	exchange string
}

// NewProducer 创建消息发布者
func NewProducer() *Producer {
	return &Producer{
		exchange: ExchangeGeekEdu,
	}
}

// Publish 发布消息（通用方法）
func (p *Producer) Publish(ctx context.Context, routingKey string, event interface{}) error {
	ch, err := GetChannel()
	if err != nil {
		return fmt.Errorf("获取 Channel 失败: %w", err)
	}

	// 序列化事件为 JSON
	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("序列化事件失败: %w", err)
	}

	// 发布消息（持久化）
	err = ch.PublishWithContext(
		ctx,
		p.exchange, // exchange
		routingKey, // routing key
		false,      // mandatory
		false,      // immediate
		amqp.Publishing{
			ContentType:  "application/json",
			Body:         body,
			DeliveryMode: amqp.Persistent, // 持久化消息
			Timestamp:    time.Now(),
		},
	)
	if err != nil {
		return fmt.Errorf("发布消息失败: %w", err)
	}

	logger.Debugf("消息已发布: routing_key=%s, body=%s", routingKey, string(body))
	return nil
}

// PublishOrderPaid 发布订单支付事件（便捷方法）
func (p *Producer) PublishOrderPaid(ctx context.Context, event interface{}) error {
	return p.Publish(ctx, RoutingKeyOrderPaid, event)
}

// PublishUserRegistered 发布用户注册事件
func (p *Producer) PublishUserRegistered(ctx context.Context, event interface{}) error {
	return p.Publish(ctx, RoutingKeyUserRegistered, event)
}

// PublishVideoUploaded 发布视频上传事件
func (p *Producer) PublishVideoUploaded(ctx context.Context, event interface{}) error {
	return p.Publish(ctx, RoutingKeyVideoUploaded, event)
}
