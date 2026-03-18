package client

import (
	"common/logger"
	"context"
	user_pb "proto/user"
	"webserver/dto"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
)

type UserClient struct {
	client user_pb.UserServiceClient
	conn   *grpc.ClientConn
}

// NewUserClient 创建新的User客户端
func NewUserClient(conn *grpc.ClientConn) *UserClient {
	client := user_pb.NewUserServiceClient(conn)
	return &UserClient{
		client: client,
		conn:   conn,
	}
}

// GetUserByID 通过ID获取用户信息
func (uc *UserClient) GetUserByID(ctx context.Context, userID int32) (*dto.UserResponse, error) {
	// 构造请求
	req := &user_pb.GetUserRequest{
		Id: userID,
	}

	// 调用gRPC方法
	resp, err := uc.client.GetUserByID(ctx, req)
	if err != nil {
		logger.Infof("调用GetUserByID失败： %v", err)
		return nil, err
	}

	logger.Debugf("GetUserByID响应: %v", resp)

	createdAt := resp.User.CreatedAt.AsTime()
	updatedAt := resp.User.UpdatedAt.AsTime()
	lastLoginTime := resp.User.LastLoginTime.AsTime()

	return &dto.UserResponse{
		ID:            resp.User.Id,
		Email:         resp.User.Email,
		Username:      resp.User.Username,
		Role:          resp.User.Role,
		Status:        resp.User.Status,
		LastLoginTime: &lastLoginTime,
		CreatedAt:     &createdAt,
		UpdatedAt:     &updatedAt,
	}, nil
}

// Login 用户登录
func (uc *UserClient) Login(ctx context.Context, user *dto.LoginRequest) (*dto.UserResponse, error) {
	// 构造请求
	req := &user_pb.LoginRequest{
		UsernameOrEmail: user.UsernameOrEmail,
		Password:        user.Password,
	}

	// 调用gRPC方法
	resp, err := uc.client.Login(ctx, req)
	if err != nil {
		logger.Infof("调用Login失败，用户名或邮箱：%s, 错误: %v", user.UsernameOrEmail, err)
		return nil, err
	}

	return &dto.UserResponse{
		ID:    resp.User.Id,
		Email: resp.User.Email,
		Role:  resp.User.Role,
	}, nil
}

// CreateUser 创建新用户
func (uc *UserClient) CreateUser(ctx context.Context, email, username, password string, role int32) (*dto.UserResponse, error) {
	// 构造请求
	req := &user_pb.CreateUserRequest{
		Email:    email,
		Username: username,
		Password: password,
		Role:     role,
	}

	// 调用gRPC方法
	resp, err := uc.client.CreateUser(ctx, req)
	if err != nil {
		logger.Infof("注册失败: %v", err)
		return nil, err
	}

	createdAt := resp.User.CreatedAt.AsTime()
	updatedAt := resp.User.UpdatedAt.AsTime()
	lastLoginTime := resp.User.LastLoginTime.AsTime()

	return &dto.UserResponse{
		ID:            resp.User.Id,
		Email:         resp.User.Email,
		Username:      resp.User.Username,
		Role:          resp.User.Role,
		Status:        resp.User.Status,
		CreatedAt:     &createdAt,
		UpdatedAt:     &updatedAt,
		LastLoginTime: &lastLoginTime,
	}, nil
}

// GetUserCount 获取用户数量
func (uc *UserClient) GetUserCount(ctx context.Context) (int32, error) {
	// 调用gRPC方法
	resp, err := uc.client.GetUserCount(ctx, &emptypb.Empty{})
	if err != nil {
		logger.Infof("调用GetUserCount失败: %v", err)
		return 0, err
	}

	return resp.Count, nil
}
