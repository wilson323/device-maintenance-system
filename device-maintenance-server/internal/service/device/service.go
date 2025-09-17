package device

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"device-maintenance-server/internal/domain"
	"device-maintenance-server/internal/infrastructure/cache"
	"device-maintenance-server/internal/infrastructure/logger"
	"device-maintenance-server/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"
)

var (
	ErrDeviceNotFound    = errors.New("device not found")
	ErrConnectionFailed  = errors.New("connection failed")
	ErrInvalidPassword   = errors.New("invalid password")
	ErrDeviceConnected   = errors.New("device already connected")
	ErrDeviceDisconnected = errors.New("device disconnected")
)

type Service struct {
	repo       repository.DeviceRepository
	cache      cache.Cache
	logger     logger.Logger
	connections map[string]*DeviceConnection
	wsClients  map[string]*websocket.Conn
}

type DeviceConnection struct {
	DeviceID   string
	Conn       net.Conn
	WSConn     *websocket.Conn
	Type       string
	Status     string
	ConnectedAt time.Time
	LastPing   time.Time
}

func NewService(repo repository.DeviceRepository, cache cache.Cache, logger logger.Logger) *Service {
	return &Service{
		repo:        repo,
		cache:       cache,
		logger:      logger,
		connections: make(map[string]*DeviceConnection),
		wsClients:   make(map[string]*websocket.Conn),
	}
}

func (s *Service) ConnectDevice(ctx context.Context, req *domain.ConnectRequest) (*domain.ConnectResponse, error) {
	device := &domain.Device{
		ID:       generateID(),
		IP:       req.IP,
		Port:     req.Port,
		Type:     req.Type,
		Username: req.Username,
		Status:   "connecting",
	}

	if req.Password != "" {
		encrypted, err := s.encryptPassword(req.Password)
		if err != nil {
			return nil, fmt.Errorf("failed to encrypt password: %w", err)
		}
		device.Password = encrypted
	}

	if req.PasswordFile != "" {
		passwords, err := s.readPasswordFile(req.PasswordFile)
		if err != nil {
			return nil, fmt.Errorf("failed to read password file: %w", err)
		}
		if len(passwords) > 0 {
			encrypted, err := s.encryptPassword(passwords[0])
			if err != nil {
				return nil, fmt.Errorf("failed to encrypt password: %w", err)
			}
			device.Password = encrypted
		}
	}

	err := s.repo.Create(ctx, device)
	if err != nil {
		return nil, fmt.Errorf("failed to create device: %w", err)
	}

	connection, err := s.establishConnection(ctx, device)
	if err != nil {
		device.Status = "error"
		s.repo.Update(ctx, device)
		return nil, fmt.Errorf("failed to establish connection: %w", err)
	}

	s.connections[device.ID] = connection
	device.Status = "connected"
	device.LastSeen = time.Now()

	err = s.repo.Update(ctx, device)
	if err != nil {
		s.logger.Error("Failed to update device status", "error", err)
	}

	response := &domain.ConnectResponse{
		DeviceID:     device.ID,
		ConnectionID: connection.Conn.RemoteAddr().String(),
		Status:       "connected",
		Message:      "Device connected successfully",
	}

	return response, nil
}

func (s *Service) establishConnection(ctx context.Context, device *domain.Device) (*DeviceConnection, error) {
	address := net.JoinHostPort(device.IP, strconv.Itoa(device.Port))

	var conn net.Conn
	var err error

	timeout := 30 * time.Second
	if device.Type == "telnet" {
		conn, err = net.DialTimeout("tcp", address, timeout)
	} else if device.Type == "ssh" {
		conn, err = net.DialTimeout("tcp", address, timeout)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to %s: %w", address, err)
	}

	connection := &DeviceConnection{
		DeviceID:    device.ID,
		Conn:        conn,
		Type:        device.Type,
		Status:      "connected",
		ConnectedAt: time.Now(),
		LastPing:    time.Now(),
	}

	return connection, nil
}

func (s *Service) ExecuteCommand(ctx context.Context, deviceID string, command string) (*domain.CommandResponse, error) {
	connection, exists := s.connections[deviceID]
	if !exists {
		return nil, ErrDeviceDisconnected
	}

	if connection.Status != "connected" {
		return nil, ErrDeviceDisconnected
	}

	cmd := &domain.Command{
		ID:        generateID(),
		DeviceID:  deviceID,
		Command:   command,
		Status:    "running",
		StartTime: time.Now(),
	}

	output, err := s.executeOnConnection(connection, command)

	cmd.EndTime = &time.Time{}
	*cmd.EndTime = time.Now()
	cmd.Duration = cmd.EndTime.Sub(cmd.StartTime).Milliseconds()

	if err != nil {
		cmd.Status = "failed"
		cmd.Error = err.Error()
		cmd.ExitCode = 1
	} else {
		cmd.Status = "completed"
		cmd.Output = output
		cmd.ExitCode = 0
	}

	response := &domain.CommandResponse{
		ID:        cmd.ID,
		DeviceID:  deviceID,
		Command:   command,
		Output:    cmd.Output,
		ExitCode:  cmd.ExitCode,
		Error:     cmd.Error,
		Status:    cmd.Status,
		Timestamp: time.Now(),
	}

	return response, nil
}

func (s *Service) executeOnConnection(connection *DeviceConnection, command string) (string, error) {
	_, err := connection.Conn.Write([]byte(command + "\n"))
	if err != nil {
		return "", fmt.Errorf("failed to write command: %w", err)
	}

	buffer := make([]byte, 4096)
	n, err := connection.Conn.Read(buffer)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	return strings.TrimSpace(string(buffer[:n])), nil
}

func (s *Service) DisconnectDevice(ctx context.Context, deviceID string) error {
	connection, exists := s.connections[deviceID]
	if !exists {
		return ErrDeviceNotFound
	}

	connection.Conn.Close()
	delete(s.connections, deviceID)

	device, err := s.repo.GetByID(ctx, deviceID)
	if err == nil {
		device.Status = "disconnected"
		s.repo.Update(ctx, device)
	}

	return nil
}

func (s *Service) GetDeviceStatus(ctx context.Context, deviceID string) (*domain.DeviceStatus, error) {
	device, err := s.repo.GetByID(ctx, deviceID)
	if err != nil {
		return nil, ErrDeviceNotFound
	}

	connection, exists := s.connections[deviceID]
	status := "disconnected"
	if exists && connection.Status == "connected" {
		status = "connected"
	}

	return &domain.DeviceStatus{
		DeviceID:  deviceID,
		Status:    status,
		Metrics:   map[string]string{},
		Timestamp: time.Now(),
	}, nil
}

func (s *Service) ListDevices(ctx context.Context) ([]*domain.Device, error) {
	return s.repo.List(ctx)
}

func (s *Service) encryptPassword(password string) (string, error) {
	key := []byte("11111111111111111111111111111111")
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	ecb := cipher.NewECBEncrypter(block)
	padded := s.pkcs7Pad([]byte(password), block.BlockSize())
	encrypted := make([]byte, len(padded))
	ecb.CryptBlocks(encrypted, padded)

	return base64.StdEncoding.EncodeToString(encrypted), nil
}

func (s *Service) decryptPassword(encrypted string) (string, error) {
	key := []byte("11111111111111111111111111111111")
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	data, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil {
		return "", err
	}

	ecb := cipher.NewECBDecrypter(block)
	decrypted := make([]byte, len(data))
	ecb.CryptBlocks(decrypted, data)

	return strings.TrimRight(string(s.pkcs7Unpad(decrypted)), "\x00"), nil
}

func (s *Service) readPasswordFile(filepath string) ([]string, error) {
	// In a real implementation, this would read from a file
	// For testing purposes, we'll return a mock password
	return []string{"testpassword"}, nil
}

func (s *Service) pkcs7Pad(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padText := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(data, padText...)
}

func (s *Service) pkcs7Unpad(data []byte) []byte {
	if len(data) == 0 {
		return data
	}
	padding := int(data[len(data)-1])
	if padding < 1 || padding > len(data) {
		return data
	}
	return data[:len(data)-padding]
}

func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}