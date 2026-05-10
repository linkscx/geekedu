package dao

import (
	"context"
	"fmt"
	"logicserver/mq"
	"logicserver/mq/events"
	"strings"
	"time"

	"common/logger"
	"logicserver/model"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// UserDAO 用户数据访问对象
type UserDAO struct {
	DB *gorm.DB
}

// NewUserDAO 创建用户DAO实例
func NewUserDAO(db *gorm.DB) *UserDAO {
	return &UserDAO{DB: db}
}

// Create 创建用户
func (dao *UserDAO) Create(user *model.User) (*model.User, error) {
	// 密码加密
	logger.Info("创建用户密码：", logger.String("password", user.Password))
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user.Password = string(hashedPassword)

	// 检查用户是否已存在
	existingUser, err := dao.GetByEmail(user.Email)
	if err == nil && existingUser != nil {
		return nil, fmt.Errorf("用户已存在，邮箱：%s", user.Email)
	} else {
		// 保存用户
		err = dao.DB.Create(user).Error
		if err != nil {
			return nil, err
		}
	}

	// 返回创建的用户
	user, err = dao.GetByEmail(user.Email)
	if err != nil {
		return nil, err
	}

	// 发布用户注册事件（异步）
	go func() {
		producer := mq.NewProducer()
		event := events.UserRegisteredEvent{
			EventID:      uuid.New().String(),
			UserID:       user.ID,
			Email:        user.Email,
			Username:     user.Username,
			RegisteredAt: time.Now(),
		}
		err := producer.PublishUserRegistered(context.Background(), event)
		if err != nil {
			logger.Errorf("发布用户注册事件失败: %v", err)
		} else {
			logger.Infof("用户注册事件已发布: user_id=%d, email=%s", user.ID, user.Email)
		}
	}()

	return user, nil
}

// GetByID 根据ID获取用户
func (dao *UserDAO) GetByID(id int32) (*model.User, error) {
	var user model.User
	err := dao.DB.First(&user, id).Error
	return &user, err
}

// GetByEmail 根据邮箱获取用户
func (dao *UserDAO) GetByEmail(email string) (*model.User, error) {
	var user model.User
	err := dao.DB.Where("email = ?", email).First(&user).Error
	return &user, err
}

// GetByUsername 根据用户名获取用户
func (dao *UserDAO) GetByUsername(username string) (*model.User, error) {
	var user model.User
	err := dao.DB.Where("username = ?", username).First(&user).Error
	return &user, err
}

// Update 更新用户
func (dao *UserDAO) Update(user *model.User) error {
	// 准备待更新的字段
	updates := map[string]interface{}{
		"email":           user.Email,
		"role":            user.Role,
		"status":          user.Status,
		"last_login_time": user.LastLoginTime,
		"username":        user.Username,
	}

	// 如果密码字段不为空，则更新密码
	if len(user.Password) > 0 {
		updates["password"] = user.Password
	}

	// 使用Updates而不是Save，只更新指定字段
	return dao.DB.Model(user).Updates(updates).Error
}

// Delete 删除用户
func (dao *UserDAO) Delete(id int32) error {
	return dao.DB.Delete(&model.User{}, id).Error
}

// GetList 获取用户列表（支持分页）
func (dao *UserDAO) GetUserList(page, pageSize int) ([]*model.User, int32, error) {
	var users []*model.User
	var total int64

	// 查询总数
	err := dao.DB.Model(&model.User{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 获取数据列表
	offset := (page - 1) * pageSize
	err = dao.DB.Offset(offset).Limit(pageSize).Find(&users).Error
	return users, int32(total), err
}

// GetUserByID 根据用户ID获取用户信息
func (dao *UserDAO) GetUserByID(userID int32) (*model.User, error) {
	var user model.User
	err := dao.DB.Where("id = ?", userID).First(&user).Error
	if err != nil {
		logger.Debugf("根据ID获取用户失败: %v", err)
		return nil, err
	}
	return &user, nil
}

// ValidateLogin 验证用户登录
func (dao *UserDAO) ValidateLogin(usernameOrEmail, password string) (*model.User, error) {
	// 查找用户
	var user *model.User
	var err error
	// 判断是用户名还是邮箱(注册时必须要求邮箱包含@符号, 用户名不能包含@符号)
	if strings.Contains(usernameOrEmail, "@") {
		user, err = dao.GetByEmail(usernameOrEmail)
	} else {
		user, err = dao.GetByUsername(usernameOrEmail)
	}
	if err != nil {
		logger.Debugf("获取用户失败：%v", err)
		return nil, err
	}

	// 验证密码
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		logger.Debugf("密码错误：%v", err)
		return nil, err
	}

	// 验证用户状态
	if user.Status != 1 {
		logger.Warn("用户状态不可用")
		return nil, gorm.ErrRecordNotFound
	}

	// 写入最后登录时间
	now := time.Now()
	user.LastLoginTime = &now
	err = dao.Update(user)
	if err != nil {
		logger.Errorf("更新最后登录时间失败：%v", err)
		return nil, err
	}

	return user, nil
}

// UpdateLastLoginTime 更新用户最后登录时间
func (dao *UserDAO) UpdateLastLoginTime(userID int32) error {
	now := time.Now()
	return dao.DB.Model(&model.User{}).Where("id = ?", userID).Update("last_login_time", &now).Error
}

// ResetPassword 重置用户密码
func (dao *UserDAO) ResetPassword(email, newPassword string) error {
	user, err := dao.GetByEmail(email)
	if err != nil {
		return err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.Password = string(hashedPassword)
	return dao.DB.Save(user).Error
}

// CountUsers 统计用户总数
func (dao *UserDAO) CountUsers() (int32, error) {
	var count int64
	err := dao.DB.Model(&model.User{}).Count(&count).Error
	return int32(count), err
}
