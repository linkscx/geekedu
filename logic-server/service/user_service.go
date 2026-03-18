package service

import (
	"logicserver/dao"
	"logicserver/model"
)

// UserService 提供用户相关的业务逻辑
type UserService struct {
	userDAO *dao.UserDAO
}

// NewUserService 创建UserService实例
func NewUserService(userDAO *dao.UserDAO) *UserService {
	return &UserService{
		userDAO: userDAO,
	}
}

// GetUserByID 根据用户ID获取用户信息
func (s *UserService) GetUserByID(id int32) (*model.User, error) {
	return s.userDAO.GetByID(id)
}

// CreateUser 创建新用户
func (s *UserService) CreateUser(user *model.User) (*model.User, error) {
	return s.userDAO.Create(user)
}

// UpdateUser 更新用户信息
func (s *UserService) UpdateUser(user *model.User) error {
	return s.userDAO.Update(user)
}

// DeleteUser 删除用户
func (s *UserService) DeleteUser(id int32) error {
	return s.userDAO.Delete(id)
}

// Login 处理用户登录
func (s *UserService) Login(usernameOrEmail, password string) (*model.User, error) {
	return s.userDAO.ValidateLogin(usernameOrEmail, password)
}

// GetUserCount 获取用户总数
func (s *UserService) GetUserCount() (int32, error) {
	return s.userDAO.CountUsers()
}
