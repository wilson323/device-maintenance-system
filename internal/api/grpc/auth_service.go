package grpc

import (
	"context"
	"time"

	"github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"device-maintenance-server/api/proto"
	"device-maintenance-server/internal/domain"
	"device-maintenance-server/internal/service/auth"
)

type AuthService struct {
	proto.UnimplementedAuthServiceServer
	authSvc *auth.Service
	logger  *logrus.Logger
}

func NewAuthService(authSvc *auth.Service, logger *logrus.Logger) *AuthService {
	return &AuthService{
		authSvc: authSvc,
		logger:  logger,
	}
}

func (s *AuthService) Login(ctx context.Context, req *proto.LoginRequest) (*proto.LoginResponse, error) {
	loginReq := &domain.LoginRequest{
		Username: req.GetUsername(),
		Password: req.GetPassword(),
	}

	response, err := s.authSvc.Login(ctx, loginReq)
	if err != nil {
		s.logger.WithError(err).Error("Login failed")
		return nil, status.Error(codes.Unauthenticated, "invalid credentials")
	}

	return &proto.LoginResponse{
		Token:      response.Token,
		ExpiresIn:  response.ExpiresIn,
		User:       s.convertUser(response.User),
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, req *proto.LogoutRequest) (*emptypb.Empty, error) {
	if err := s.authSvc.Logout(ctx, req.GetUserId()); err != nil {
		s.logger.WithError(err).Error("Logout failed")
		return nil, status.Error(codes.Internal, "logout failed")
	}

	return &emptypb.Empty{}, nil
}

func (s *AuthService) RefreshToken(ctx context.Context, req *proto.RefreshTokenRequest) (*proto.RefreshTokenResponse, error) {
	response, err := s.authSvc.RefreshToken(ctx, req.GetRefreshToken())
	if err != nil {
		s.logger.WithError(err).Error("Token refresh failed")
		return nil, status.Error(codes.Unauthenticated, "invalid refresh token")
	}

	return &proto.RefreshTokenResponse{
		Token:     response.Token,
		ExpiresIn: response.ExpiresIn,
	}, nil
}

func (s *AuthService) ChangePassword(ctx context.Context, req *proto.ChangePasswordRequest) (*emptypb.Empty, error) {
	changeReq := &domain.ChangePasswordRequest{
		OldPassword: req.GetOldPassword(),
		NewPassword: req.GetNewPassword(),
	}

	if err := s.authSvc.ChangePassword(ctx, req.GetUserId(), changeReq); err != nil {
		s.logger.WithError(err).Error("Password change failed")
		return nil, status.Error(codes.Internal, "password change failed")
	}

	return &emptypb.Empty{}, nil
}

func (s *AuthService) ValidateToken(ctx context.Context, req *proto.ValidateTokenRequest) (*proto.ValidateTokenResponse, error) {
	claims, err := s.authSvc.ValidateToken(ctx, req.GetToken())
	if err != nil {
		s.logger.WithError(err).Error("Token validation failed")
		return &proto.ValidateTokenResponse{
			Valid: false,
		}, nil
	}

	return &proto.ValidateTokenResponse{
		Valid:    true,
		UserId:   claims.UserID,
		Username: claims.Username,
		Roles:    claims.Roles,
		ExpiresAt: timestamppb.New(claims.ExpiresAt.Time),
	}, nil
}

func (s *AuthService) Register(ctx context.Context, req *proto.RegisterRequest) (*proto.User, error) {
	registerReq := &domain.RegisterRequest{
		Username: req.GetUsername(),
		Email:    req.GetEmail(),
		Password: req.GetPassword(),
		FullName: req.GetFullName(),
	}

	user, err := s.authSvc.Register(ctx, registerReq)
	if err != nil {
		s.logger.WithError(err).Error("Registration failed")
		return nil, status.Error(codes.AlreadyExists, "user already exists")
	}

	return s.convertUser(user), nil
}

func (s *AuthService) GetUser(ctx context.Context, req *proto.GetUserRequest) (*proto.User, error) {
	user, err := s.authSvc.GetUser(ctx, req.GetUserId())
	if err != nil {
		s.logger.WithError(err).Error("Get user failed")
		return nil, status.Error(codes.NotFound, "user not found")
	}

	return s.convertUser(user), nil
}

func (s *AuthService) UpdateUser(ctx context.Context, req *proto.UpdateUserRequest) (*proto.User, error) {
	user := &domain.User{
		ID:       req.GetId(),
		Username: req.GetUsername(),
		Email:    req.GetEmail(),
		FullName: req.GetFullName(),
		Avatar:   req.GetAvatar(),
		Roles:    req.GetRoles(),
		IsActive: req.GetIsActive(),
	}

	updatedUser, err := s.authSvc.UpdateUser(ctx, user)
	if err != nil {
		s.logger.WithError(err).Error("Update user failed")
		return nil, status.Error(codes.Internal, "update user failed")
	}

	return s.convertUser(updatedUser), nil
}

func (s *AuthService) DeleteUser(ctx context.Context, req *proto.DeleteUserRequest) (*emptypb.Empty, error) {
	if err := s.authSvc.DeleteUser(ctx, req.GetUserId()); err != nil {
		s.logger.WithError(err).Error("Delete user failed")
		return nil, status.Error(codes.Internal, "delete user failed")
	}

	return &emptypb.Empty{}, nil
}

func (s *AuthService) ListUsers(ctx context.Context, req *proto.ListUsersRequest) (*proto.ListUsersResponse, error) {
	filter := auth.UserFilter{
		Search: req.GetSearch(),
		Offset: int(req.GetOffset()),
		Limit:  int(req.GetLimit()),
		SortBy: req.GetSortBy(),
		SortDir: req.GetSortOrder(),
	}

	if req.GetActive() {
		active := true
		filter.Active = &active
	}

	if req.GetRole() != "" {
		filter.Role = req.GetRole()
	}

	users, total, err := s.authSvc.ListUsers(ctx, filter)
	if err != nil {
		s.logger.WithError(err).Error("List users failed")
		return nil, status.Error(codes.Internal, "list users failed")
	}

	response := &proto.ListUsersResponse{
		Users: make([]*proto.User, len(users)),
		Total: total,
	}

	for i, user := range users {
		response.Users[i] = s.convertUser(user)
	}

	return response, nil
}

func (s *AuthService) HasPermission(ctx context.Context, req *proto.HasPermissionRequest) (*proto.HasPermissionResponse, error) {
	hasPermission := s.authSvc.HasPermission(ctx, req.GetUserId(), req.GetPermission())
	return &proto.HasPermissionResponse{
		HasPermission: hasPermission,
	}, nil
}

func (s *AuthService) HasRole(ctx context.Context, req *proto.HasRoleRequest) (*proto.HasRoleResponse, error) {
	hasRole := s.authSvc.HasRole(ctx, req.GetUserId(), req.GetRole())
	return &proto.HasRoleResponse{
		HasRole: hasRole,
	}, nil
}

func (s *AuthService) convertUser(user *domain.User) *proto.User {
	var lastLogin, createdAt, updatedAt *timestamppb.Timestamp
	if user.LastLogin != nil {
		lastLogin = timestamppb.New(*user.LastLogin)
	}
	if !user.CreatedAt.IsZero() {
		createdAt = timestamppb.New(user.CreatedAt)
	}
	if !user.UpdatedAt.IsZero() {
		updatedAt = timestamppb.New(user.UpdatedAt)
	}

	return &proto.User{
		Id:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		FullName:  user.FullName,
		Avatar:    user.Avatar,
		Roles:     user.Roles,
		IsActive:  user.IsActive,
		LastLogin: lastLogin,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}
}