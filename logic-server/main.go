package main

import (
	"common/logger"
	"context"
	"logicserver/config"
	"logicserver/dao"
	"logicserver/db"
	"logicserver/mq"
	"logicserver/mq/handlers"
	"logicserver/server"
	"logicserver/service"
	"time"

	"gorm.io/gorm"
)

// 应用依赖
type AppDependencies struct {
	// 数据库连接
	DB *gorm.DB

	// 数据访问对象DAO
	UserDAO     *dao.UserDAO
	CourseDAO   *dao.CourseDAO
	OrderDAO    *dao.OrderDAO
	ExpiryDAO   *dao.ExpiryDAO
	CategoryDAO *dao.CategoryDAO
	QuestionDAO *dao.QuestionDAO

	// 业务逻辑服务Service
	UserService     *service.UserService
	CourseService   *service.CourseService
	OrderService    *service.OrderService
	OSSService      *service.OSSService
	CategoryService *service.CategoryService
	EmailService    *service.EmailService
	QuestionService *service.QuestionService

	// 消息队列
	MQProducer *mq.Producer

	// gRPC服务Server
	UserServer     *server.UserServer
	CourseServer   *server.CourseServer
	OrderServer    *server.OrderServer
	CategoryServer *server.CategoryServer
	QuestionServer *server.QuestionServer
}

// GetUserServer 获取UserServer实例
func (d *AppDependencies) GetUserServer() *server.UserServer {
	if d.UserServer == nil {
		d.UserServer = server.NewUserServer(d.UserService)
	}
	return d.UserServer
}

// GetCourseServer 获取CourseServer实例
func (d *AppDependencies) GetCourseServer() *server.CourseServer {
	if d.CourseServer == nil {
		d.CourseServer = server.NewCourseServer(d.CourseService, d.OSSService, d.UserService)
	}
	return d.CourseServer
}

// GetOrderServer 获取OrderServer实例
func (d *AppDependencies) GetOrderServer() *server.OrderServer {
	if d.OrderServer == nil {
		d.OrderServer = server.NewOrderServer(d.OrderService, d.UserDAO, d.CourseDAO, d.MQProducer)
	}
	return d.OrderServer
}

// GetCategoryServer 获取CategoryServer实例
func (d *AppDependencies) GetCategoryServer() *server.CategoryServer {
	if d.CategoryServer == nil {
		d.CategoryServer = server.NewCategoryServer(d.CategoryService)
	}
	return d.CategoryServer
}

// GetQuestionServer 获取QuestionServer实例
func (d *AppDependencies) GetQuestionServer() *server.QuestionServer {
	if d.QuestionServer == nil {
		d.QuestionServer = server.NewQuestionServer(d.QuestionService)
	}
	return d.QuestionServer
}

func main() {
	// 获取配置
	appConfig := config.GetConfig()
	logger.Info("配置加载完成")
	logger.Debugf("当前配置: %+v", appConfig)

	// 初始化数据库连接
	db.InitDB()
	logger.Info("数据库初始化完成")

	// 初始化 RabbitMQ
	err := mq.InitRabbitMQ()
	if err != nil {
		logger.Fatalf("RabbitMQ 初始化失败: %v", err)
	}
	logger.Info("RabbitMQ 初始化完成")

	// 初始化依赖
	deps := initDependencies(db.DB)

	// 启动消息消费者
	go startConsumers(deps)

	// 注册优雅关闭
	defer mq.CloseRabbitMQ()

	// 启动GRPC服务，注入依赖
	server.SetupGrpcServer(deps)
}

// 初始化依赖
func initDependencies(db *gorm.DB) *AppDependencies {
	// 初始化DAO
	userDAO := dao.NewUserDAO(db)
	courseDAO := dao.NewCourseDAO(db)
	orderDAO := dao.NewOrderDAO(db)
	expiryDAO := dao.NewExpiryDAO(db)
	categoryDAO := dao.NewCategoryDAO(db)
	questionDAO := dao.NewQuestionDAO(db)

	// 初始化服务
	userService := service.NewUserService(userDAO)
	courseService := service.NewCourseService(courseDAO, expiryDAO)
	ossService := service.NewOSSService()
	orderService := service.NewOrderService(orderDAO, expiryDAO)
	categoryService := service.NewCategoryService(categoryDAO)
	emailService := service.NewEmailService()
	questionService := service.NewQuestionService(questionDAO, courseDAO)

	// 初始化消息队列生产者
	mqProducer := mq.NewProducer()

	return &AppDependencies{
		// db
		DB: db,
		// dao
		UserDAO:     userDAO,
		CourseDAO:   courseDAO,
		OrderDAO:    orderDAO,
		ExpiryDAO:   expiryDAO,
		CategoryDAO: categoryDAO,
		QuestionDAO: questionDAO,

		// service
		UserService:     userService,
		CourseService:   courseService,
		OSSService:      ossService,
		OrderService:    orderService,
		CategoryService: categoryService,
		EmailService:    emailService,
		QuestionService: questionService,

		// mq
		MQProducer: mqProducer,
	}
}

// startConsumers 启动消息消费者
func startConsumers(deps *AppDependencies) {
	ctx := context.Background()

	// 定义消费者配置
	consumers := []struct {
		name    string
		queue   string
		handler mq.MessageHandler
	}{
		{
			name:    "订单支付事件消费者",
			queue:   mq.QueueOrderPaid,
			handler: handlers.NewOrderHandler(deps.EmailService).HandleOrderPaid,
		},
		{
			name:    "用户注册事件消费者",
			queue:   mq.QueueUserRegistered,
			handler: handlers.NewUserHandler(deps.EmailService).HandleUserRegistered,
		},
		{
			name:    "视频上传事件消费者",
			queue:   mq.QueueVideoUploaded,
			handler: handlers.NewVideoHandler(deps.CourseDAO).HandleVideoUploaded,
		},
	}

	// 启动所有消费者，带重试机制
	for _, cfg := range consumers {
		go startConsumerWithRetry(ctx, cfg.name, cfg.queue, cfg.handler)
	}

	logger.Info("所有消息消费者已启动")
}

// startConsumerWithRetry 启动消费者并在失败时自动重试
func startConsumerWithRetry(ctx context.Context, name, queue string, handler mq.MessageHandler) {
	maxRetries := 5
	retryDelay := 5 * time.Second

	for attempt := 1; attempt <= maxRetries; attempt++ {
		consumer := mq.NewConsumer(queue, handler)
		logger.Infof("启动 %s (尝试 %d/%d)", name, attempt, maxRetries)

		err := consumer.Start(ctx)
		if err == nil {
			// 正常退出（通常是 context 取消）
			logger.Infof("%s 正常停止", name)
			return
		}

		// 启动失败，记录错误
		logger.Errorf("%s 启动失败 (尝试 %d/%d): %v", name, attempt, maxRetries, err)

		// 检查是否是 context 取消
		if ctx.Err() != nil {
			logger.Infof("%s 停止重试（context 已取消）", name)
			return
		}

		// 如果还有重试次数，等待后重试
		if attempt < maxRetries {
			logger.Infof("%s 将在 %v 后重试", name, retryDelay)
			time.Sleep(retryDelay)
		} else {
			logger.Errorf("%s 达到最大重试次数，停止重试", name)
		}
	}
}
