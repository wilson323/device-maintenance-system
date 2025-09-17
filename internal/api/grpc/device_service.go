package grpc

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"device-maintenance-server/api/proto"
	"device-maintenance-server/internal/domain"
	"device-maintenance-server/internal/pkg/errors"
	"device-maintenance-server/internal/service/auth"
	"device-maintenance-server/internal/service/device"
)

type DeviceService struct {
	proto.UnimplementedDeviceServiceServer
	deviceSvc *device.Service
	logger    *logrus.Logger
}

func NewDeviceService(deviceSvc *device.Service, logger *logrus.Logger) *DeviceService {
	return &DeviceService{
		deviceSvc: deviceSvc,
		logger:    logger,
	}
}

func (s *DeviceService) ConnectDevice(ctx context.Context, req *proto.ConnectDeviceRequest) (*proto.ConnectDeviceResponse, error) {
	// Get user info from context
	userID := auth.GetUserID(ctx)
	if userID == "" {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}

	// Check permissions
	if !s.deviceSvc.HasPermission(ctx, userID, "device:write") {
		return nil, status.Error(codes.PermissionDenied, "permission denied")
	}

	// Convert request
	connectReq := &domain.ConnectRequest{
		IP:             req.GetIp(),
		ConnectionType: req.GetConnectionType().String(),
		Port:           int(req.GetConnectionType().GetPort()),
		Username:       req.GetCredentials().GetUsername(),
		Password:       req.GetCredentials().GetPassword(),
		PasswordFile:   req.GetCredentials().GetPasswordFilePath(),
		Timeout:        int(req.GetTimeout()),
	}

	// Connect device
	device, err := s.deviceSvc.ConnectDevice(ctx, connectReq)
	if err != nil {
		s.logger.WithError(err).Error("Failed to connect device")
		return nil, status.Error(codes.Internal, err.Error())
	}

	// Convert response
	response := &proto.ConnectDeviceResponse{
		DeviceId: device.ID,
		Status:   device.Status,
		Message:  "Device connected successfully",
		Device:    s.convertDevice(device),
	}

	return response, nil
}

func (s *DeviceService) DisconnectDevice(ctx context.Context, req *proto.DisconnectDeviceRequest) (*emptypb.Empty, error) {
	userID := auth.GetUserID(ctx)
	if userID == "" {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}

	if !s.deviceSvc.HasPermission(ctx, userID, "device:write") {
		return nil, status.Error(codes.PermissionDenied, "permission denied")
	}

	if err := s.deviceSvc.DisconnectDevice(ctx, req.GetDeviceId()); err != nil {
		s.logger.WithError(err).Error("Failed to disconnect device")
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &emptypb.Empty{}, nil
}

func (s *DeviceService) GetDevice(ctx context.Context, req *proto.GetDeviceRequest) (*proto.Device, error) {
	userID := auth.GetUserID(ctx)
	if userID == "" {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}

	if !s.deviceSvc.HasPermission(ctx, userID, "device:read") {
		return nil, status.Error(codes.PermissionDenied, "permission denied")
	}

	device, err := s.deviceSvc.GetDevice(ctx, req.GetDeviceId())
	if err != nil {
		s.logger.WithError(err).Error("Failed to get device")
		return nil, status.Error(codes.NotFound, "device not found")
	}

	return s.convertDevice(device), nil
}

func (s *DeviceService) ListDevices(ctx context.Context, req *proto.ListDevicesRequest) (*proto.ListDevicesResponse, error) {
	userID := auth.GetUserID(ctx)
	if userID == "" {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}

	if !s.deviceSvc.HasPermission(ctx, userID, "device:read") {
		return nil, status.Error(codes.PermissionDenied, "permission denied")
	}

	filter := device.DeviceFilter{
		Status:         req.GetStatus(),
		ConnectionType: req.GetConnectionType(),
		Search:         req.GetSearch(),
		Offset:         int(req.GetOffset()),
		Limit:          int(req.GetLimit()),
		SortBy:         req.GetSortBy(),
		SortOrder:      req.GetSortOrder(),
	}

	devices, total, err := s.deviceSvc.ListDevices(ctx, filter)
	if err != nil {
		s.logger.WithError(err).Error("Failed to list devices")
		return nil, status.Error(codes.Internal, err.Error())
	}

	response := &proto.ListDevicesResponse{
		Devices: make([]*proto.Device, len(devices)),
		Total:   total,
	}

	for i, device := range devices {
		response.Devices[i] = s.convertDevice(device)
	}

	return response, nil
}

func (s *DeviceService) ExecuteCommand(ctx context.Context, req *proto.ExecuteCommandRequest) (*proto.ExecuteCommandResponse, error) {
	userID := auth.GetUserID(ctx)
	if userID == "" {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}

	if !s.deviceSvc.HasPermission(ctx, userID, "command:execute") {
		return nil, status.Error(codes.PermissionDenied, "permission denied")
	}

	execReq := &domain.ExecuteCommandRequest{
		DeviceID: req.GetDeviceId(),
		Command:  req.GetCommand(),
		Timeout:  int(req.GetTimeout()),
		Type:     req.GetType(),
		Priority: int(req.GetPriority()),
	}

	result, err := s.deviceSvc.ExecuteCommand(ctx, execReq)
	if err != nil {
		s.logger.WithError(err).Error("Failed to execute command")
		return nil, status.Error(codes.Internal, err.Error())
	}

	response := &proto.ExecuteCommandResponse{
		CommandId: result.ID,
		Status:    result.Status,
		Message:   "Command executed successfully",
	}

	return response, nil
}

func (s *DeviceService) ExecuteCommandStream(req *proto.ExecuteCommandRequest, stream proto.DeviceService_ExecuteCommandStreamServer) error {
	userID := auth.GetUserID(stream.Context())
	if userID == "" {
		return status.Error(codes.Unauthenticated, "unauthenticated")
	}

	if !s.deviceSvc.HasPermission(stream.Context(), userID, "command:execute") {
		return status.Error(codes.PermissionDenied, "permission denied")
	}

	execReq := &domain.ExecuteCommandRequest{
		DeviceID: req.GetDeviceId(),
		Command:  req.GetCommand(),
		Timeout:  int(req.GetTimeout()),
		Type:     req.GetType(),
		Priority: int(req.GetPriority()),
	}

	// Send initial response
	stream.Send(&proto.CommandStreamResponse{
		CommandId: uuid.New().String(),
		DeviceId:  req.GetDeviceId(),
		Command:   req.GetCommand(),
		Status:    "running",
		Timestamp: timestamppb.Now(),
	})

	// Simulate command execution with streaming output
	for i := 0; i < 5; i++ {
		output := fmt.Sprintf("Command output line %d\n", i+1)

		response := &proto.CommandStreamResponse{
			CommandId: uuid.New().String(),
			DeviceId:  req.GetDeviceId(),
			Command:   req.GetCommand(),
			Output:    output,
			Status:    "running",
			Timestamp: timestamppb.Now(),
		}

		if err := stream.Send(response); err != nil {
			s.logger.WithError(err).Error("Failed to send stream response")
			return err
		}

		time.Sleep(500 * time.Millisecond)
	}

	// Send final response
	finalResponse := &proto.CommandStreamResponse{
		CommandId: uuid.New().String(),
		DeviceId:  req.GetDeviceId(),
		Command:   req.GetCommand(),
		Output:    "Command completed successfully",
		ExitCode:  0,
		Status:    "completed",
		Duration:  2500,
		Timestamp: timestamppb.Now(),
	}

	return stream.Send(finalResponse)
}

func (s *DeviceService) GetCommand(ctx context.Context, req *proto.GetCommandRequest) (*proto.Command, error) {
	userID := auth.GetUserID(ctx)
	if userID == "" {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}

	if !s.deviceSvc.HasPermission(ctx, userID, "command:read") {
		return nil, status.Error(codes.PermissionDenied, "permission denied")
	}

	// This would need to be implemented in the device service
	return nil, status.Error(codes.Unimplemented, "not implemented")
}

func (s *DeviceService) ListCommands(ctx context.Context, req *proto.ListCommandsRequest) (*proto.ListCommandsResponse, error) {
	userID := auth.GetUserID(ctx)
	if userID == "" {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}

	if !s.deviceSvc.HasPermission(ctx, userID, "command:read") {
		return nil, status.Error(codes.PermissionDenied, "permission denied")
	}

	// This would need to be implemented in the device service
	return nil, status.Error(codes.Unimplemented, "not implemented")
}

func (s *DeviceService) CancelCommand(ctx context.Context, req *proto.CancelCommandRequest) (*emptypb.Empty, error) {
	userID := auth.GetUserID(ctx)
	if userID == "" {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}

	if !s.deviceSvc.HasPermission(ctx, userID, "command:execute") {
		return nil, status.Error(codes.PermissionDenied, "permission denied")
	}

	// This would need to be implemented in the device service
	return nil, status.Error(codes.Unimplemented, "not implemented")
}

func (s *DeviceService) GetDeviceStatus(ctx context.Context, req *proto.GetDeviceStatusRequest) (*proto.DeviceStatus, error) {
	userID := auth.GetUserID(ctx)
	if userID == "" {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}

	if !s.deviceSvc.HasPermission(ctx, userID, "device:read") {
		return nil, status.Error(codes.PermissionDenied, "permission denied")
	}

	status, err := s.deviceSvc.GetDeviceStatus(ctx, req.GetDeviceId())
	if err != nil {
		s.logger.WithError(err).Error("Failed to get device status")
		return nil, status.Error(codes.Internal, err.Error())
	}

	return s.convertDeviceStatus(status), nil
}

func (s *DeviceService) GetDeviceMetrics(ctx context.Context, req *proto.GetDeviceMetricsRequest) (*proto.DeviceMetrics, error) {
	userID := auth.GetUserID(ctx)
	if userID == "" {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}

	if !s.deviceSvc.HasPermission(ctx, userID, "device:read") {
		return nil, status.Error(codes.PermissionDenied, "permission denied")
	}

	status, err := s.deviceSvc.GetDeviceStatus(ctx, req.GetDeviceId())
	if err != nil {
		s.logger.WithError(err).Error("Failed to get device metrics")
		return nil, status.Error(codes.Internal, err.Error())
	}

	return s.convertDeviceMetrics(status.Metrics), nil
}

func (s *DeviceService) UpdateDeviceMetrics(ctx context.Context, req *proto.UpdateDeviceMetricsRequest) (*emptypb.Empty, error) {
	userID := auth.GetUserID(ctx)
	if userID == "" {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}

	if !s.deviceSvc.HasPermission(ctx, userID, "device:write") {
		return nil, status.Error(codes.PermissionDenied, "permission denied")
	}

	metrics := s.convertProtoMetrics(req.GetMetrics())
	if err := s.deviceSvc.UpdateDeviceMetrics(ctx, req.GetDeviceId(), metrics); err != nil {
		s.logger.WithError(err).Error("Failed to update device metrics")
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &emptypb.Empty{}, nil
}

func (s *DeviceService) BatchExecuteCommand(ctx context.Context, req *proto.BatchExecuteCommandRequest) (*proto.BatchExecuteCommandResponse, error) {
	userID := auth.GetUserID(ctx)
	if userID == "" {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}

	if !s.deviceSvc.HasPermission(ctx, userID, "command:execute") {
		return nil, status.Error(codes.PermissionDenied, "permission denied")
	}

	batchReq := &domain.BatchCommandRequest{
		DeviceIDs: req.GetDeviceIds(),
		Command:   req.GetCommand(),
		Timeout:   int(req.GetTimeout()),
		Type:      req.GetType(),
		Priority:  int(req.GetPriority()),
	}

	response, err := s.deviceSvc.BatchExecuteCommand(ctx, batchReq)
	if err != nil {
		s.logger.WithError(err).Error("Failed to batch execute command")
		return nil, status.Error(codes.Internal, err.Error())
	}

	return s.convertBatchCommandResponse(response), nil
}

// Helper functions for conversion
func (s *DeviceService) convertDevice(device *domain.Device) *proto.Device {
	var lastSeen, createdAt, updatedAt *timestamppb.Timestamp
	if !device.LastSeen.IsZero() {
		lastSeen = timestamppb.New(device.LastSeen)
	}
	if !device.CreatedAt.IsZero() {
		createdAt = timestamppb.New(device.CreatedAt)
	}
	if !device.UpdatedAt.IsZero() {
		updatedAt = timestamppb.New(device.UpdatedAt)
	}

	var connectionType proto.ConnectionType_Type
	switch device.ConnectionType {
	case "telnet":
		connectionType = proto.ConnectionType_TELNET
	case "ssh":
		connectionType = proto.ConnectionType_SSH
	}

	return &proto.Device{
		Id:           device.ID,
		Ip:           device.IP,
		Hostname:     device.Hostname,
		DeviceName:   device.DeviceName,
		SerialNumber: device.SerialNumber,
		Model:        device.Model,
		Vendor:       device.Vendor,
		Firmware:     device.Firmware,
		Status:       device.Status,
		ConnectionType: &proto.ConnectionType{
			Type: connectionType,
			Port: int32(device.Port),
		},
		Location:    device.Location,
		Description: device.Description,
		Tags:        device.Tags,
		Metrics:     s.convertDeviceMetrics(device.Metrics),
		LastSeen:    lastSeen,
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	}
}

func (s *DeviceService) convertDeviceStatus(status *domain.DeviceStatus) *proto.DeviceStatus {
	var lastSeen *timestamppb.Timestamp
	if !status.LastSeen.IsZero() {
		lastSeen = timestamppb.New(status.LastSeen)
	}

	return &proto.DeviceStatus{
		DeviceId:    status.DeviceID,
		Status:      status.Status,
		Metrics:     s.convertDeviceMetrics(status.Metrics),
		LastSeen:    lastSeen,
		IsConnected: status.IsConnected,
	}
}

func (s *DeviceService) convertDeviceMetrics(metrics *domain.DeviceMetrics) *proto.DeviceMetrics {
	if metrics == nil {
		return &proto.DeviceMetrics{}
	}

	return &proto.DeviceMetrics{
		CpuUsage:     metrics.CPUUsage,
		MemoryUsage:  metrics.MemoryUsage,
		DiskUsage:    metrics.DiskUsage,
		Uptime:       metrics.Uptime,
		Temperature:  metrics.Temperature,
		NetworkIn:    metrics.NetworkIn,
		NetworkOut:   metrics.NetworkOut,
	}
}

func (s *DeviceService) convertProtoMetrics(metrics *proto.DeviceMetrics) *domain.DeviceMetrics {
	if metrics == nil {
		return &domain.DeviceMetrics{}
	}

	return &domain.DeviceMetrics{
		CPUUsage:    metrics.GetCpuUsage(),
		MemoryUsage: metrics.GetMemoryUsage(),
		DiskUsage:   metrics.GetDiskUsage(),
		Uptime:      metrics.GetUptime(),
		Temperature: metrics.GetTemperature(),
		NetworkIn:   metrics.GetNetworkIn(),
		NetworkOut:  metrics.GetNetworkOut(),
	}
}

func (s *DeviceService) convertBatchCommandResponse(response *domain.BatchCommandResponse) *proto.BatchExecuteCommandResponse {
	results := make([]*proto.CommandResult, len(response.Results))
	for i, result := range response.Results {
		results[i] = &proto.CommandResult{
			DeviceId:  result.DeviceID,
			Command:   result.Command,
			Output:    result.Output,
			Error:     result.Error,
			ExitCode:  int32(result.ExitCode),
			Duration:  result.Duration,
			Status:    result.Status,
			Timestamp: timestamppb.New(result.Timestamp),
		}
	}

	return &proto.BatchExecuteCommandResponse{
		BatchId: response.BatchID,
		Results: results,
		Total:   int32(response.Total),
		Success: int32(response.Success),
		Failed:  int32(response.Failed),
	}
}