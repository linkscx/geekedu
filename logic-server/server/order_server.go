package server

import (
	"common/logger"
	"context"
	"logicserver/dao"
	"logicserver/model"
	"logicserver/mq"
	"logicserver/mq/events"
	"logicserver/service"
	order_pb "proto/order"
	"time"

	"github.com/golang/protobuf/ptypes/timestamp"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// OrderServer 实现订单相关的gRPC服务
type OrderServer struct {
	orderService *service.OrderService
	userDAO      *dao.UserDAO
	courseDAO    *dao.CourseDAO
	mqProducer   *mq.Producer
	order_pb.UnimplementedOrderServiceServer
}

// NewOrderServer 创建一个新的OrderServer实例
func NewOrderServer(orderService *service.OrderService, userDAO *dao.UserDAO, courseDAO *dao.CourseDAO, mqProducer *mq.Producer) *OrderServer {
	return &OrderServer{
		orderService: orderService,
		userDAO:      userDAO,
		courseDAO:    courseDAO,
		mqProducer:   mqProducer,
	}
}

// CreateOrder 创建订单
func (s *OrderServer) CreateOrder(
	ctx context.Context, req *order_pb.CreateOrderRequest,
) (*order_pb.CreateOrderResponse, error) {
	logger.Debugf("创建订单请求到达order_server: UserID=%d, CourseID=%d, Duration=%d, Amount=%.2f",
		req.UserId, req.CourseId, req.Duration, req.Amount)

	// 构造订单模型
	order := &model.Order{
		UserID:   req.UserId,
		CourseID: req.CourseId,
		Duration: req.Duration,
		Amount:   req.Amount,
		Status:   0, // 初始状态为未支付
	}

	// 调用OrderService创建订单
	orderNumber, err := s.orderService.CreateOrder(order)
	if err != nil {
		logger.Debugf("创建订单失败: %v", err)
		return nil, err
	}

	logger.Debugln("订单创建成功")

	// 返回创建订单的响应
	return &order_pb.CreateOrderResponse{
		OrderNumber: orderNumber,
	}, nil
}

// PayOrder 支付订单
func (s *OrderServer) PayOrder(
	ctx context.Context, req *order_pb.PayOrderRequest,
) (*order_pb.PayOrderResponse, error) {
	logger.Debugf("支付订单请求到达order_server: OrderNumber=%s", req.OrderNumber)

	//! 模拟支付过程
	// 调用OrderService处理支付逻辑
	userID, courseID, duration, err := s.orderService.PayOrder(req.OrderNumber)
	if err != nil {
		if err.Error() == "订单已支付，无需重复支付" {
			logger.Debugf("订单已支付，无需重复支付: %s", req.OrderNumber)
			return &order_pb.PayOrderResponse{
				Success: false,
				Message: err.Error(),
			}, nil
		}
		logger.Debugf("支付订单失败: %v", err)
		return nil, err
	}
	logger.Debugln("订单支付成功")

	// 新增/更新用户已购课程有效期
	err = s.orderService.AddOrUpdateExpiry(userID, courseID, duration)
	if err != nil {
		logger.Debugf("更新用户课程有效期失败: %v", err)
		return nil, err
	}
	logger.Debugf("用户课程有效期更新成功, UserID=%d, CourseID=%d, Duration=%d", userID, courseID, duration)

	// 发布订单支付事件（异步）
	go func() {
		// 获取订单详情
		order, err := s.orderService.GetOrderDetail(req.OrderNumber)
		if err != nil {
			logger.Errorf("获取订单详情失败，无法发布事件: %v", err)
			return
		}

		// 获取用户信息
		user, err := s.userDAO.GetUserByID(userID)
		if err != nil {
			logger.Errorf("获取用户信息失败，无法发布事件: %v", err)
			return
		}

		// 获取课程信息
		course, err := s.courseDAO.GetCourseByID(courseID)
		if err != nil {
			logger.Errorf("获取课程信息失败，无法发布事件: %v", err)
			return
		}

		// 构建事件
		event := events.OrderPaidEvent{
			EventID:     uuid.New().String(),
			OrderNumber: req.OrderNumber,
			UserID:      userID,
			CourseID:    courseID,
			Amount:      order.Amount,
			Duration:    duration,
			PaidAt:      time.Now(),
			UserEmail:   user.Email,
			CourseName:  course.Title,
		}

		// 发布事件
		err = s.mqProducer.PublishOrderPaid(context.Background(), event)
		if err != nil {
			logger.Errorf("发布订单支付事件失败: %v", err)
			// 不影响主流程，仅记录日志
		} else {
			logger.Infof("订单支付事件已发布: order_number=%s", req.OrderNumber)
		}
	}()

	// 返回支付订单的响应
	return &order_pb.PayOrderResponse{
		Success: true,
		Message: "支付订单成功",
	}, nil
}

// GetOrderDetail 获取订单详情
func (s *OrderServer) GetOrderDetail(
	ctx context.Context, req *order_pb.GetOrderDetailRequest,
) (*order_pb.GetOrderDetailResponse, error) {
	logger.Debugf("获取订单详情请求到达order_server: OrderNumber=%s", req.OrderNumber)

	// 调用OrderService获取订单详情
	order, err := s.orderService.GetOrderDetail(req.OrderNumber)
	if err != nil {
		logger.Debugf("获取订单详情失败: %v", err)
		return nil, err
	}

	logger.Debugln("订单详情获取成功")

	var createdAt *timestamp.Timestamp
	if order.CreatedAt != nil {
		createdAt = timestamppb.New(*order.CreatedAt)
	}

	// 返回订单详情的响应
	return &order_pb.GetOrderDetailResponse{
		UserId:    order.UserID,
		CourseId:  order.CourseID,
		Duration:  order.Duration,
		Amount:    order.Amount,
		Status:    order.Status,
		CreatedAt: createdAt,
	}, nil
}
