package mq

import (
	"common/logger"
	"fmt"
	"os"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

var (
	conn     *amqp.Connection
	channel  *amqp.Channel
	connOnce sync.Once
	connMu   sync.RWMutex
)

// InitRabbitMQ 初始化 RabbitMQ 连接（应用启动时调用一次）
func InitRabbitMQ() error {
	var err error
	connOnce.Do(func() {
		rabbitmqURL := os.Getenv("RABBITMQ_URL")
		if rabbitmqURL == "" {
			err = fmt.Errorf("RABBITMQ_URL 环境变量未设置")
			return
		}

		// 建立连接（带重试机制）
		for i := 0; i < 5; i++ {
			conn, err = amqp.Dial(rabbitmqURL)
			if err == nil {
				break
			}
			logger.Warnf("RabbitMQ 连接失败，重试 %d/5: %v", i+1, err)
			time.Sleep(time.Second * 2)
		}
		if err != nil {
			err = fmt.Errorf("RabbitMQ 连接失败: %w", err)
			return
		}

		// 创建 Channel
		channel, err = conn.Channel()
		if err != nil {
			conn.Close()
			err = fmt.Errorf("创建 RabbitMQ Channel 失败: %w", err)
			return
		}

		// 设置 QoS（每次只处理一条消息，防止消费者过载）
		err = channel.Qos(1, 0, false)
		if err != nil {
			channel.Close()
			conn.Close()
			err = fmt.Errorf("设置 QoS 失败: %w", err)
			return
		}

		logger.Info("RabbitMQ 连接成功")

		// 声明 Exchange 和 Queue
		err = setupTopology()
		if err != nil {
			channel.Close()
			conn.Close()
			err = fmt.Errorf("设置 RabbitMQ 拓扑失败: %w", err)
			return
		}
	})
	return err
}

// GetChannel 获取 RabbitMQ Channel（线程安全）
func GetChannel() (*amqp.Channel, error) {
	connMu.RLock()
	defer connMu.RUnlock()

	if channel == nil || channel.IsClosed() {
		return nil, fmt.Errorf("RabbitMQ Channel 未初始化或已关闭")
	}
	return channel, nil
}

// CloseRabbitMQ 关闭 RabbitMQ 连接（应用关闭时调用）
func CloseRabbitMQ() {
	connMu.Lock()
	defer connMu.Unlock()

	if channel != nil {
		channel.Close()
		logger.Info("RabbitMQ Channel 已关闭")
	}
	if conn != nil {
		conn.Close()
		logger.Info("RabbitMQ 连接已关闭")
	}
}

// setupTopology 声明 Exchange、Queue 和 Binding
func setupTopology() error {
	// 声明 Topic Exchange
	err := channel.ExchangeDeclare(
		ExchangeGeekEdu, // exchange name
		"topic",         // exchange type
		true,            // durable（持久化）
		false,           // auto-deleted
		false,           // internal
		false,           // no-wait
		nil,             // arguments
	)
	if err != nil {
		return fmt.Errorf("声明 Exchange 失败: %w", err)
	}

	// 声明队列和绑定
	queues := []struct {
		name       string
		routingKey string
	}{
		{QueueOrderPaid, RoutingKeyOrderPaid},
		{QueueUserRegistered, RoutingKeyUserRegistered},
		{QueueVideoUploaded, RoutingKeyVideoUploaded},
	}

	for _, q := range queues {
		// 声明队列（持久化）
		_, err := channel.QueueDeclare(
			q.name, // queue name
			true,   // durable
			false,  // auto-delete
			false,  // exclusive
			false,  // no-wait
			amqp.Table{
				"x-dead-letter-exchange":    ExchangeGeekEdu + ".dlx",
				"x-dead-letter-routing-key": q.name + ".dlq",
				"x-message-ttl":             86400000, // 24小时消息过期
			},
		)
		if err != nil {
			return fmt.Errorf("声明队列 %s 失败: %w", q.name, err)
		}

		// 绑定队列到 Exchange
		err = channel.QueueBind(
			q.name,          // queue name
			q.routingKey,    // routing key
			ExchangeGeekEdu, // exchange
			false,           // no-wait
			nil,             // arguments
		)
		if err != nil {
			return fmt.Errorf("绑定队列 %s 失败: %w", q.name, err)
		}
	}

	// 声明死信队列 Exchange
	err = channel.ExchangeDeclare(
		ExchangeGeekEdu+".dlx",
		"topic",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("声明死信 Exchange 失败: %w", err)
	}

	// 为每个队列创建对应的死信队列
	for _, q := range queues {
		dlqName := q.name + ".dlq"
		_, err := channel.QueueDeclare(
			dlqName,
			true,
			false,
			false,
			false,
			nil,
		)
		if err != nil {
			return fmt.Errorf("声明死信队列 %s 失败: %w", dlqName, err)
		}

		err = channel.QueueBind(
			dlqName,
			dlqName,
			ExchangeGeekEdu+".dlx",
			false,
			nil,
		)
		if err != nil {
			return fmt.Errorf("绑定死信队列 %s 失败: %w", dlqName, err)
		}
	}

	logger.Info("RabbitMQ 拓扑结构设置完成")
	return nil
}
