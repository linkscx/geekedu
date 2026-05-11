package routes

import (
	// "webserver/controllers"
	// "webserver/middleware"

	"webserver/controllers"
	"webserver/middleware"

	"github.com/gin-gonic/gin"
)

// AppDependencies 应用依赖接口
type AppDependencies interface {
	GetUserController() *controllers.UserController
	GetCourseController() *controllers.CourseController
	GetOrderController() *controllers.OrderController
	GetCategoryController() *controllers.CategoryController
	GetQuestionController() *controllers.QuestionController
}

// SetupRouter 配置所有路由
func SetupRouter(deps AppDependencies) *gin.Engine {
	r := gin.Default()

	// 关闭 trailing slash 重定向
	r.RedirectTrailingSlash = false

	// 创建控制器实例
	userController := deps.GetUserController()
	courseController := deps.GetCourseController()
	orderController := deps.GetOrderController()
	categoryController := deps.GetCategoryController()
	questionController := deps.GetQuestionController()

	//TODO 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	//TODO API 路由组
	api := r.Group("/api")
	{
		v1 := api.Group("/v1")
		{
			//! 无需认证的路由

			// 登录相关路由
			auth := v1.Group("/auth")
			{
				// 登录
				auth.POST("/login", userController.Login)
				// 登出
				auth.POST("/logout", userController.Logout)
				// 注册
				auth.POST("/register", userController.CreateUser)
			}

			// 课程相关路由
			courseGroup := v1.Group("/courses")
			{
				// 列出所有课程
				courseGroup.GET("/list", courseController.ListCourses)
				// 获取课程详情
				courseGroup.GET("/detail/:id", courseController.GetCourseByID)
			}

			// 分类相关路由
			categoryGroup := v1.Group("/categories")
			{
				// 列出所有分类
				categoryGroup.GET("", categoryController.GetCategories)
			}

			//! 需要登录的路由
			authorized := v1.Group("/")
			authorized.Use(middleware.JWTAuth())
			{
				// 用户相关路由
				userGroup := authorized.Group("/user")
				{
					// 获取当前用户信息
					userGroup.GET("/profile", userController.Profile)
				}

				// 课程相关路由
				courseGroup := authorized.Group("/courses")
				{
					// 获取用户已购买课程
					courseGroup.GET("/purchased", courseController.GetMyPurchasedCourses)
					// 根据课程ID获取题目列表（需要购买课程或是课程拥有者）
					courseGroup.GET("/:course_id/questions", questionController.GetQuestionsByCourseID)
				}

				// 订单相关路由
				orderGroup := authorized.Group("/orders")
				{
					// 创建订单
					orderGroup.POST("", orderController.CreateOrder)
					// 支付订单
					orderGroup.POST("/pay", orderController.PayOrder)
					// 获取订单详情
					orderGroup.GET("/detail/:order_number", orderController.GetOrderDetail)
				}

				// 课程视频相关路由
				playerGroup := authorized.Group("/video")
				{
					// 获取课程视频播放地址
					playerGroup.GET("",
						//TODO 第一步: 经过课程鉴权中间件
						middleware.CourseAccessAuth(courseController.CourseClient),
						//TODO 第二步: 获取播放地址
						courseController.GetCourseVideoPlayUrl,
					)
				}

				// 课程封面相关路由
				coverGroup := authorized.Group("/cover")
				{
					// 获取课程封面图片地址
					coverGroup.GET("", courseController.GetCourseCoverImageUrl)
				}

				//! 需要管理员权限的路由
				admin := authorized.Group("/admin")
				admin.Use(middleware.AdminAuth())
				{
					// 课程相关路由
					courseGroup := admin.Group("/courses")
					{
						// 创建课程
						courseGroup.POST("", courseController.CreateCourse)
						//! 以下路由需要课程所有者权限
						// 更新课程
						courseGroup.PUT("/:id",
							middleware.CourseOwnerAuth(courseController.CourseClient),
							courseController.UpdateCourse)
						// 删除课程
						courseGroup.DELETE("/:id",
							middleware.CourseOwnerAuth(courseController.CourseClient),
							courseController.DeleteCourse)
						// 课程绑定分类
						courseGroup.PUT("/bind-categories/:id",
							middleware.CourseOwnerAuth(courseController.CourseClient),
							courseController.BindCourseCategories)
						// 课程重写绑定分类
						courseGroup.PUT("/rebind-categories/:id",
							middleware.CourseOwnerAuth(courseController.CourseClient),
							courseController.RebindCourseCategories)
						// 初始化上传预签名URL
						courseGroup.POST("/init-upload/:id",
							middleware.CourseOwnerAuth(courseController.CourseClient),
							courseController.InitUpload)
						// 初始化分片上传预签名URL
						courseGroup.POST("/init-multipart-upload/:id",
							middleware.CourseOwnerAuth(courseController.CourseClient),
							courseController.InitMultipartUpload)
						// 完成封面上传, 更新courses表里的cover_image字段
						courseGroup.PUT("/complete-upload-cover/:id",
							middleware.CourseOwnerAuth(courseController.CourseClient),
							courseController.UpdateCoverImage)
						// 完成课程视频上传
						courseGroup.PUT("/complete-multipart-upload/:id",
							middleware.CourseOwnerAuth(courseController.CourseClient),
							courseController.CompleteMultipartUpload,
						)
						// 追加课程视频路径
						courseGroup.PUT("/update-video-info/:id",
							middleware.CourseOwnerAuth(courseController.CourseClient),
							courseController.UpdateVideoInfo,
						)
						// 获取用户发布的课程
						courseGroup.GET("/my-published", courseController.GetMyPublishedCourses)
					}

					// 分类相关路由
					categoryGroup := admin.Group("/categories")
					{
						// 创建分类
						categoryGroup.POST("", categoryController.CreateCategory)
						// 删除分类
						categoryGroup.DELETE("/:id", categoryController.DeleteCategory)
						// 根据课程ID获取分类
						categoryGroup.GET("/by-course/:course_id", courseController.GetCategoriesByCourseID)
					}

					// 题目相关路由
					questionGroup := admin.Group("/questions")
					{
						// 创建题目
						questionGroup.POST("", questionController.CreateQuestion)
						// 更新题目
						questionGroup.PUT("", questionController.UpdateQuestion)
						// 删除题目
						questionGroup.DELETE("/:id", questionController.DeleteQuestion)
						// 获取题目详情
						questionGroup.GET("/:id", questionController.GetQuestionByID)
						// 获取题目列表
						questionGroup.GET("", questionController.ListQuestions)
						// AI生成题目
						questionGroup.POST("/ai-generate", questionController.AIGenerateQuestions)
					}
				}
			}
		}
	}
	return r
}
