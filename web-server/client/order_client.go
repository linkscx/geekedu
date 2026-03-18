package client

import (
	"context"
	"errors"
	order_pb "proto/order"
	"webserver/dto"

	"google.golang.org/grpc"
)

// OrderClient 订单客户端
type OrderClient struct {
	grpcClient order_pb.OrderServiceClient
	conn       *grpc.ClientConn
}

// NewOrderClient 创建新的Order客户端
func NewOrderClient(conn *grpc.ClientConn) *OrderClient {
	grpcClient := order_pb.NewOrderServiceClient(conn)
	return &OrderClient{
		grpcClient: grpcClient,
		conn:       conn,
	}
}

// CreateOrder 创建订单
func (oc *OrderClient) CreateOrder(
	ctx context.Context, r *dto.CreateOrderRequest) (string, error) {

	req := &order_pb.CreateOrderRequest{
		UserId:   ctx.Value("user_id").(int32),
		CourseId: int32(r.CourseID),
		Duration: int32(r.Duration),
		Amount:   r.Amount,
	}

	resp, err := oc.grpcClient.CreateOrder(ctx, req)

	if err != nil {
		return "", err
	}

	return resp.OrderNumber, nil
}

// PayOrder 支付订单
func (oc *OrderClient) PayOrder(
	ctx context.Context, r *dto.PayOrderRequest) error {

	req := &order_pb.PayOrderRequest{
		OrderNumber: r.OrderNumber,
	}

	resp, err := oc.grpcClient.PayOrder(ctx, req)

	if !resp.Success {
		err = errors.New(resp.Message)
	}

	if err != nil {
		return err
	}

	return nil
}

// GetOrderDetail 获取订单详情
func (oc *OrderClient) GetOrderDetail(
	ctx context.Context, orderNumber string) (*dto.GetOrderDetailResponse, error) {

	req := &order_pb.GetOrderDetailRequest{
		OrderNumber: orderNumber,
	}

	resp, err := oc.grpcClient.GetOrderDetail(ctx, req)

	if err != nil {
		return nil, err
	}

	return &dto.GetOrderDetailResponse{
		UserId:    resp.UserId,
		CourseId:  resp.CourseId,
		Duration:  resp.Duration,
		Amount:    resp.Amount,
		Status:    resp.Status,
		CreatedAt: resp.CreatedAt.AsTime(),
	}, nil
}
