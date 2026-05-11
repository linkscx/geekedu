package main

import (
	"common/logger"
	"webserver/client"
	"webserver/config"
	"webserver/controllers"
	"webserver/routes"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

// 应用依赖
type AppDependencies struct {
	// gRPC客户端
	UserClient     *client.UserClient
	CourseClient   *client.CourseClient
	OrderClient    *client.OrderClient
	CategoryClient *client.CategoryClient
	QuestionClient *client.QuestionClient

	// 控制器
	userController     *controllers.UserController
	courseController   *controllers.CourseController
	orderController    *controllers.OrderController
	categoryController *controllers.CategoryController
	questionController *controllers.QuestionController
}

// GetUserController 获取用户控制器
func (d *AppDependencies) GetUserController() *controllers.UserController {
	if d.userController == nil {
		d.userController = controllers.NewUserController(d.UserClient)
	}
	return d.userController
}

// GetCourseController 获取课程控制器
func (d *AppDependencies) GetCourseController() *controllers.CourseController {
	if d.courseController == nil {
		d.courseController = controllers.NewCourseController(d.CourseClient)
	}
	return d.courseController
}

// GetOrderController 获取订单控制器
func (d *AppDependencies) GetOrderController() *controllers.OrderController {
	if d.orderController == nil {
		d.orderController = controllers.NewOrderController(d.OrderClient, d.UserClient, d.CourseClient)
	}
	return d.orderController
}

// GetCategoryController 获取分类控制器
func (d *AppDependencies) GetCategoryController() *controllers.CategoryController {
	if d.categoryController == nil {
		d.categoryController = controllers.NewCategoryController(d.CategoryClient)
	}
	return d.categoryController
}

// GetQuestionController 获取题目控制器
func (d *AppDependencies) GetQuestionController() *controllers.QuestionController {
	if d.questionController == nil {
		d.questionController = controllers.NewQuestionController(d.QuestionClient, d.CourseClient)
	}
	return d.questionController
}

func main() {
	// 加载应用配置
	appConfig := config.GetConfig()
	logger.Info("配置加载完成")
	logger.Debugf("当前配置: %+v", appConfig)

	// 设置Gin模式
	gin.SetMode(appConfig.Mode)

	// 启动gRPC客户端
	conn := client.SetupGrpcClient()

	// 初始化依赖
	deps := initDependencies(conn)

	// 设置路由
	r := routes.SetupRouter(deps)

	// 日志输出
	logger.Info("服务器启动于 " + appConfig.ServerPort + " 端口，运行模式: " + appConfig.Mode)

	// 启动服务器
	err := r.Run(appConfig.ServerPort)
	if err != nil {
		logger.Fatal("Gin服务器启动失败: " + err.Error())
	}
}

// 初始化依赖
func initDependencies(conn *grpc.ClientConn) *AppDependencies {
	// 创建User客户端
	userClient := client.NewUserClient(conn)
	// 创建Course客户端
	courseClient := client.NewCourseClient(conn)
	// 创建Order客户端
	orderClient := client.NewOrderClient(conn)
	// 创建Category客户端
	categoryClient := client.NewCategoryClient(conn)
	// 创建Question客户端
	questionClient := client.NewQuestionClient(conn)

	return &AppDependencies{
		UserClient:     userClient,
		CourseClient:   courseClient,
		OrderClient:    orderClient,
		CategoryClient: categoryClient,
		QuestionClient: questionClient,
	}
}
