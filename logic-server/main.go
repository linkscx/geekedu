package main

import (
	"common/logger"
	"logicserver/config"
	"logicserver/dao"
	"logicserver/db"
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
		d.OrderServer = server.NewOrderServer(d.OrderService)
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
	// 初始化依赖
	deps := initDependencies(db.DB)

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
	}
}
