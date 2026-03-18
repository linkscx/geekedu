package dao

import (
	"common/logger"
	"errors"
	"logicserver/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// OrderDAO 处理订单相关的数据库操作
type OrderDAO struct {
	db *gorm.DB
}

// NewOrderDAO 创建一个新的OrderDAO实例
func NewOrderDAO(db *gorm.DB) *OrderDAO {
	return &OrderDAO{
		db: db,
	}
}

// CreateOrder 在数据库中创建一个新的订单记录
func (dao *OrderDAO) CreateOrder(order *model.Order) (string, error) {
	logger.Debugf("创建订单请求到达order_dao: %+v", order)
	order.OrderNumber = uuid.New().String()
	result := dao.db.Create(order)
	if result.Error != nil {
		logger.Debugf("数据库创建订单失败: %v", result.Error)
		return "", result.Error
	}
	logger.Debugln("数据库订单创建成功")
	return order.OrderNumber, nil
}

// PayOrder 更新订单状态为已支付
func (dao *OrderDAO) PayOrder(orderNumber string) (int32, int32, int32, error) {
	var order model.Order
	err := dao.db.Where("order_number = ?", orderNumber).First(&order).Error
	if err != nil {
		logger.Debugf("数据库查询订单失败: %v", err)
		return 0, 0, 0, err
	}

	if order.Status == 1 {
		logger.Debugln("订单已支付，无需重复支付")
		return 0, 0, 0, errors.New("订单已支付，无需重复支付")
	}

	order.Status = 1 // 更新状态为已支付
	err = dao.db.Save(&order).Error
	if err != nil {
		logger.Debugf("数据库更新订单状态失败: %v", err)
		return 0, 0, 0, err
	}

	logger.Debugln("数据库订单状态更新成功")
	logger.Debugf("order info: %+v", order)
	return order.UserID, order.CourseID, order.Duration, nil
}

// GetOrderDetail 根据订单号查询订单详情
func (dao *OrderDAO) GetOrderDetail(orderNumber string) (*model.Order, error) {
	var order model.Order
	err := dao.db.Where("order_number = ?", orderNumber).First(&order).Error
	if err != nil {
		logger.Debugf("数据库查询订单详情失败: %v", err)
		return nil, err
	}
	logger.Debugln("数据库订单详情查询成功")
	return &order, nil
}
