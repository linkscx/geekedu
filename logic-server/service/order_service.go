package service

import (
	"common/logger"
	"logicserver/dao"
	"logicserver/model"
)

// OrderService 处理订单相关的业务逻辑
type OrderService struct {
	orderDao  *dao.OrderDAO
	expiryDAO *dao.ExpiryDAO
}

// NewOrderService 创建一个新的 OrderService 实例
func NewOrderService(orderDao *dao.OrderDAO, expiryDAO *dao.ExpiryDAO) *OrderService {
	return &OrderService{
		orderDao:  orderDao,
		expiryDAO: expiryDAO,
	}
}

// CreateOrder 创建一个新的订单
func (s *OrderService) CreateOrder(order *model.Order) (string, error) {
	logger.Debugln("创建订单请求到达order_service")
	return s.orderDao.CreateOrder(order)
}

// PayOrder 处理订单支付逻辑
func (s *OrderService) PayOrder(orderNumber string) (int32, int32, int32, error) {
	logger.Debugln("支付订单请求到达order_service")
	return s.orderDao.PayOrder(orderNumber)
}

// AddOrUpdateExpiry 新增或更新用户已购课程的有效期
func (s *OrderService) AddOrUpdateExpiry(userID, courseID int32, duration int32) error {
	return s.expiryDAO.AddOrUpdateExpiry(userID, courseID, duration)
}

// GetOrderDetail 获取订单详情
func (s *OrderService) GetOrderDetail(orderNumber string) (*model.Order, error) {
	logger.Debugln("获取订单详情请求到达order_service")
	return s.orderDao.GetOrderDetail(orderNumber)
}
