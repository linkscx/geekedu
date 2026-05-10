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

	// 业务逻辑服务Service
	UserService     *service.UserService
	CourseService   *service.CourseService
	OrderService    *service.OrderService
	OSSService      *service.OSSService
	CategoryService *service.CategoryService
	EmailService    *service.EmailService

	// 消息队列
	MQProducer *mq.Producer

	// gRPC服务Server
	UserServer     *server.UserServer
	CourseServer   *server.CourseServer
	OrderServer    *server.OrderServer
	CategoryServer *server.CategoryServer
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

	// 初始化服务
	userService := service.NewUserService(userDAO)
	courseService := service.NewCourseService(courseDAO, expiryDAO)
	ossService := service.NewOSSService()
	orderService := service.NewOrderService(orderDAO, expiryDAO)
	categoryService := service.NewCategoryService(categoryDAO)
	emailService := service.NewEmailService()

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

		// service
		UserService:     userService,
		CourseService:   courseService,
		OSSService:      ossService,
		OrderService:    orderService,
		CategoryService: categoryService,
		EmailService:    emailService,

		// mq
		MQProducer: mqProducer,
	}
}

// startConsumers 启动消息消费者
func startConsumers(deps *AppDependencies) {
	ctx := context.Background()

	// 订单支付事件消费者
	orderHandler := handlers.NewOrderHandler(deps.EmailService)
	orderConsumer := mq.NewConsumer(mq.QueueOrderPaid, orderHandler.HandleOrderPaid)
	go func() {
		if err := orderConsumer.Start(ctx); err != nil {
			logger.Errorf("订单消费者启动失败: %v", err)
		}
	}()

	// 用户注册事件消费者
	userHandler := handlers.NewUserHandler(deps.EmailService)
	userConsumer := mq.NewConsumer(mq.QueueUserRegistered, userHandler.HandleUserRegistered)
	go func() {
		if err := userConsumer.Start(ctx); err != nil {
			logger.Errorf("用户消费者启动失败: %v", err)
		}
	}()

	// 视频上传事件消费者
	videoHandler := handlers.NewVideoHandler(deps.CourseDAO)
	videoConsumer := mq.NewConsumer(mq.QueueVideoUploaded, videoHandler.HandleVideoUploaded)
	go func() {
		if err := videoConsumer.Start(ctx); err != nil {
			logger.Errorf("视频消费者启动失败: %v", err)
		}
	}()

	logger.Info("所有消息消费者已启动")
}
