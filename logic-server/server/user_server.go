package server

import (
	"common/logger"
	"context"
	"logicserver/model"
	"logicserver/service"
	user_pb "proto/user"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type UserServer struct {
	user_pb.UnimplementedUserServiceServer
	userService *service.UserService
}

// NewUserServer 创建UserServer实例
func NewUserServer(userService *service.UserService) *UserServer {
	return &UserServer{
		userService: userService,
	}
}

// GetUserByID 根据用户ID获取用户信息
func (s *UserServer) GetUserByID(ctx context.Context, req *user_pb.GetUserRequest) (*user_pb.GetUserResponse, error) {
	user, err := s.userService.GetUserByID(req.Id)
	if err != nil {
		return nil, err
	}

	var createdAt, updatedAt, lastLoginTime *timestamppb.Timestamp
	if user.CreatedAt != nil {
		createdAt = timestamppb.New(*user.CreatedAt)
	}
	if user.UpdatedAt != nil {
		updatedAt = timestamppb.New(*user.UpdatedAt)
	}
	if user.LastLoginTime != nil {
		lastLoginTime = timestamppb.New(*user.LastLoginTime)
	}

	logger.Debugf("CreatedAt: %v, UpdatedAt: %v, LastLoginTime: %v", createdAt, updatedAt, lastLoginTime)

	return &user_pb.GetUserResponse{
		User: &user_pb.User{
			Id:            user.ID,
			Email:         user.Email,
			Username:      user.Username,
			Role:          user.Role,
			Status:        user.Status,
			CreatedAt:     createdAt,
			UpdatedAt:     updatedAt,
			LastLoginTime: lastLoginTime,
		},
	}, nil
}

// Login 处理用户登录请求
func (s *UserServer) Login(ctx context.Context, req *user_pb.LoginRequest) (*user_pb.LoginResponse, error) {
	user, err := s.userService.Login(req.UsernameOrEmail, req.Password)
	if err != nil {
		return nil, err
	}

	return &user_pb.LoginResponse{
		User: &user_pb.User{
			Id:    user.ID,
			Email: user.Email,
			Role:  user.Role,
		},
	}, nil
}

// CreateUser 创建新用户
func (s *UserServer) CreateUser(ctx context.Context, req *user_pb.CreateUserRequest) (*user_pb.CreateUserResponse, error) {
	user := &model.User{
		Email:    req.Email,
		Username: req.Username,
		Password: req.Password,
		Role:     req.Role,
		Status:   1, // 默认状态为激活
	}

	var err error
	user, err = s.userService.CreateUser(user)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "注册失败: %v", err)
	}

	var createdAt, updatedAt, lastLoginTime *timestamppb.Timestamp
	if user.CreatedAt != nil {
		createdAt = timestamppb.New(*user.CreatedAt)
	}
	if user.UpdatedAt != nil {
		updatedAt = timestamppb.New(*user.UpdatedAt)
	}
	if user.LastLoginTime != nil {
		lastLoginTime = timestamppb.New(*user.LastLoginTime)
	}

	return &user_pb.CreateUserResponse{
		User: &user_pb.User{
			Id:            user.ID,
			Email:         user.Email,
			Username:      user.Username,
			Role:          user.Role,
			Status:        user.Status,
			CreatedAt:     createdAt,
			UpdatedAt:     updatedAt,
			LastLoginTime: lastLoginTime,
		},
	}, nil
}

// GetUserCount 获取用户数量
func (s *UserServer) GetUserCount(ctx context.Context, req *emptypb.Empty) (
	*user_pb.GetUserCountResponse, error) {
	count, err := s.userService.GetUserCount()
	if err != nil {
		return nil, status.Errorf(codes.Internal, "获取用户数量失败: %v", err)
	}

	return &user_pb.GetUserCountResponse{
		Count: count,
	}, nil
}
