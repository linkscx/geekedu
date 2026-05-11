package controllers

import (
	"common/logger"
	"strings"
	"webserver/client"
	"webserver/config"
	"webserver/dto"
	"webserver/utils"

	"github.com/gin-gonic/gin"
)

// UserController 用户控制器
type UserController struct {
	UserClient *client.UserClient
}

// NewUserController 创建用户控制器
func NewUserController(userClient *client.UserClient) *UserController {
	return &UserController{
		UserClient: userClient,
	}
}

// CreateUser 创建新用户
func (a *UserController) CreateUser(c *gin.Context) {
	var req dto.RegisterRequest
	// 请求参数绑定
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, "无效的请求参数")
		return
	}

	// 调用UserClient创建用户
	user, err := a.UserClient.CreateUser(c.Request.Context(), req.Email, req.Username, req.Password, req.Role)
	if err != nil {
		if strings.Contains(err.Error(), "用户已存在") {
			utils.BusinessError(c, "注册失败: 用户已存在")
			return
		}
		logger.Debugf("创建用户失败: %v", err)
		utils.InternalError(c, "注册失败")
		return
	}

	// 构建响应
	response := &dto.UserResponse{
		ID:            user.ID,
		Email:         user.Email,
		Username:      user.Username,
		Role:          user.Role,
		Status:        user.Status,
		LastLoginTime: user.LastLoginTime,
		CreatedAt:     user.CreatedAt,
		UpdatedAt:     user.UpdatedAt,
	}

	utils.SuccessWithMsg(c, "用户创建成功", response)
}

// Login 用户登录
func (a *UserController) Login(c *gin.Context) {
	var req dto.LoginRequest

	// 请求参数绑定
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, "无效的请求参数")
		return
	}

	// 验证用户是否存在且密码正确
	user, err := a.UserClient.Login(c.Request.Context(), &req)

	if err != nil {
		logger.Debugf("用户登录失败: %v", err)
		utils.Unauthorized(c, "用户名或密码错误")
		return
	}

	// 生成JWT令牌
	token, err := utils.GenerateToken(user)
	if err != nil {
		utils.InternalError(c, "生成令牌失败")
		return
	}

	// 构建响应
	jwtConfig := config.GetJWTConfig()
	ExpiryIn := int(jwtConfig.TokenExpiry.Seconds())

	// 设置HttpOnly Cookie
	c.SetCookie(
		"token",                         // cookie名称
		token,                           // cookie值
		ExpiryIn,                        // 过期时间（秒）
		"/",                             // 路径
		"",                              // 域名（空表示当前域名）
		c.Request.URL.Scheme == "https", // 仅在HTTPS连接时启用安全标志
		true,                            // HttpOnly, 禁止JavaScript访问
	)

	// 返回响应（不包含token，但包含其他信息）
	utils.SuccessWithMsg(c, "登录成功", dto.LoginResponse{
		TokenType: "Bearer",
		ExpiryIn:  ExpiryIn,
	})
}

// Logout 用户登出
func (a *UserController) Logout(c *gin.Context) {
	// 清除token Cookie
	c.SetCookie(
		"token",                         // cookie名称
		"",                              // cookie值设置为空
		-1,                              // 过期时间设为负数，立即过期
		"/",                             // 路径
		"",                              // 域名（空表示当前域名）
		c.Request.URL.Scheme == "https", // 仅在HTTPS连接时启用安全标志
		true,                            // HttpOnly，禁止JavaScript访问
	)

	utils.Success(c, nil)
}

// Profile 获取当前用户信息
func (a *UserController) Profile(c *gin.Context) {
	// 从上下文中获取用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "未登录")
		return
	}

	logger.Debugf("获取用户信息，用户ID: %v, 类型%T", userID, userID)

	// 安全的类型断言
	userIDInt32, ok := userID.(int32)
	if !ok {
		logger.Errorf("用户ID类型断言失败，期望 int32，实际类型: %T", userID)
		utils.InternalError(c, "用户ID类型错误")
		return
	}

	// 获取用户信息
	user, err := a.UserClient.GetUserByID(c.Request.Context(), userIDInt32)
	if err != nil {
		logger.Debugf("获取用户信息失败: %v", err)
		utils.InternalError(c, "获取用户信息失败")
		return
	}

	// 构建响应
	response := &dto.UserResponse{
		ID:            user.ID,
		Email:         user.Email,
		Username:      user.Username,
		Role:          user.Role,
		Status:        user.Status,
		LastLoginTime: user.LastLoginTime,
		CreatedAt:     user.CreatedAt,
		UpdatedAt:     user.UpdatedAt,
	}

	utils.Success(c, response)
}

// GetUserCount 获取用户数量
func (a *UserController) GetUserCount(c *gin.Context) {
	// 调用UserClient获取用户数量
	count, err := a.UserClient.GetUserCount(c.Request.Context())
	if err != nil {
		logger.Debugf("获取用户数量失败: %v", err)
		utils.InternalError(c, "获取用户数量失败")
		return
	}

	// 构建响应
	response := map[string]int32{
		"count": count,
	}

	utils.Success(c, response)
}
