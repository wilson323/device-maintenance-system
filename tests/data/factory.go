package data

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"gorm.io/gorm"

	"device-maintenance-server/internal/domain"
)

// TestDataFactory creates test data for the application
type TestDataFactory struct {
	db    *gorm.DB
	rand  *rand.Rand
	count int
}

// NewTestDataFactory creates a new test data factory
func NewTestDataFactory(db *gorm.DB) *TestDataFactory {
	return &TestDataFactory{
		db:   db,
		rand: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// CreateTestData creates a complete set of test data
func (f *TestDataFactory) CreateTestData() error {
	// Create users
	if err := f.CreateUsers(); err != nil {
		return fmt.Errorf("failed to create users: %w", err)
	}

	// Create devices
	if err := f.CreateDevices(); err != nil {
		return fmt.Errorf("failed to create devices: %w", err)
	}

	// Create commands
	if err := f.CreateCommands(); err != nil {
		return fmt.Errorf("failed to create commands: %w", err)
	}

	// Create audit logs
	if err := f.CreateAuditLogs(); err != nil {
		return fmt.Errorf("failed to create audit logs: %w", err)
	}

	return nil
}

// CreateUsers creates test users
func (f *TestDataFactory) CreateUsers() error {
	users := []*domain.User{
		{
			Username:     "admin",
			Email:        "admin@example.com",
			PasswordHash:  "$2a$10$N9qo8uLOickgx2ZMRZoMy.Mrq5f8j2v5J/6JkFzT9J1J1J1J1J1J1", // "password"
			Role:         "admin",
			FirstName:    "Admin",
			LastName:     "User",
			IsActive:     true,
			LastLoginAt:  time.Now(),
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
		{
			Username:     "operator",
			Email:        "operator@example.com",
			PasswordHash:  "$2a$10$N9qo8uLOickgx2ZMRZoMy.Mrq5f8j2v5J/6JkFzT9J1J1J1J1J1J1", // "password"
			Role:         "operator",
			FirstName:    "Operator",
			LastName:     "User",
			IsActive:     true,
			LastLoginAt:  time.Now(),
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
		{
			Username:     "viewer",
			Email:        "viewer@example.com",
			PasswordHash:  "$2a$10$N9qo8uLOickgx2ZMRZoMy.Mrq5f8j2v5J/6JkFzT9J1J1J1J1J1J1", // "password"
			Role:         "viewer",
			FirstName:    "Viewer",
			LastName:     "User",
			IsActive:     true,
			LastLoginAt:  time.Now(),
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
		{
			Username:     "inactive",
			Email:        "inactive@example.com",
			PasswordHash:  "$2a$10$N9qo8uLOickgx2ZMRZoMy.Mrq5f8j2v5J/6JkFzT9J1J1J1J1J1J1", // "password"
			Role:         "operator",
			FirstName:    "Inactive",
			LastName:     "User",
			IsActive:     false,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
	}

	for _, user := range users {
		if err := f.db.Create(user).Error; err != nil {
			return fmt.Errorf("failed to create user %s: %w", user.Username, err)
		}
	}

	return nil
}

// CreateDevices creates test devices
func (f *TestDataFactory) CreateDevices() error {
	devices := []*domain.Device{
		{
			ID:           "device-001",
			Name:         "Router-001",
			IP:           "192.168.1.1",
			Port:         22,
			Type:         "ssh",
			Username:     "admin",
			Password:     "password123",
			Status:       "connected",
			Location:     "Data Center A",
			Description:  "Main router for network A",
			OSVersion:    "Cisco IOS 15.1",
			Model:        "Cisco 2911",
			SerialNumber: "FOC1234ABCD",
			LastConnected: time.Now(),
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
		{
			ID:           "device-002",
			Name:         "Switch-001",
			IP:           "192.168.1.2",
			Port:         22,
			Type:         "ssh",
			Username:     "admin",
			Password:     "password123",
			Status:       "connected",
			Location:     "Data Center A",
			Description:  "Core switch for network A",
			OSVersion:    "Cisco IOS 15.2",
			Model:        "Cisco 2960X",
			SerialNumber: "FOC5678EFGH",
			LastConnected: time.Now(),
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
		{
			ID:           "device-003",
			Name:         "Firewall-001",
			IP:           "192.168.1.3",
			Port:         22,
			Type:         "ssh",
			Username:     "admin",
			Password:     "password123",
			Status:       "disconnected",
			Location:     "Data Center B",
			Description:  "Main firewall for perimeter security",
			OSVersion:    "FortiOS 6.4",
			Model:        "Fortigate 100E",
			SerialNumber: "FG100E123456789",
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
		{
			ID:           "device-004",
			Name:         "Legacy-Router-001",
			IP:           "192.168.1.4",
			Port:         23,
			Type:         "telnet",
			Username:     "admin",
			Password:     "password123",
			Status:       "disconnected",
			Location:     "Remote Office",
			Description:  "Legacy router for remote connectivity",
			OSVersion:    "Cisco IOS 12.4",
			Model:        "Cisco 1841",
			SerialNumber: "FOC9012IJKL",
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
		{
			ID:           "device-005",
			Name:         "Server-001",
			IP:           "192.168.1.5",
			Port:         22,
			Type:         "ssh",
			Username:     "root",
			Password:     "password123",
			Status:       "connected",
			Location:     "Data Center A",
			Description:  "Application server for web services",
			OSVersion:    "Ubuntu 20.04 LTS",
			Model:        "Dell R740",
			SerialNumber: "CZ123456789",
			CPUUsage:     45.5,
			MemoryUsage:  60.2,
			DiskUsage:    75.8,
			LastConnected: time.Now(),
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
	}

	for _, device := range devices {
		if err := f.db.Create(device).Error; err != nil {
			return fmt.Errorf("failed to create device %s: %w", device.ID, err)
		}
	}

	return nil
}

// CreateCommands creates test commands
func (f *TestDataFactory) CreateCommands() error {
	commands := []*domain.Command{
		{
			ID:          "cmd-001",
			DeviceID:    "device-001",
			UserID:      "1",
			Command:     "show running-config",
			Type:        "configuration",
			Status:      "completed",
			Output:      "Building configuration...\nCurrent configuration : 1234 bytes\n...",
			ExitCode:    0,
			Duration:    2500,
			ExecutedAt:  time.Now(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "cmd-002",
			DeviceID:    "device-002",
			UserID:      "1",
			Command:     "show interface status",
			Type:        "monitoring",
			Status:      "completed",
			Output:      "Port      Name               Status       Vlan       Duplex  Speed Type\nGi1/0/1   connected          connected    1          a-full a-1000 10/100/1000BaseTX\n...",
			ExitCode:    0,
			Duration:    1200,
			ExecutedAt:  time.Now(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "cmd-003",
			DeviceID:    "device-003",
			UserID:      "2",
			Command:     "get system status",
			Type:        "monitoring",
			Status:      "failed",
			Output:      "Connection timeout",
			ExitCode:    -1,
			Duration:    5000,
			ExecutedAt:  time.Now(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "cmd-004",
			DeviceID:    "device-001",
			UserID:      "3",
			Command:     "show version",
			Type:        "monitoring",
			Status:      "running",
			ExitCode:    0,
			Duration:    0,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "cmd-005",
			DeviceID:    "device-005",
			UserID:      "1",
			Command:     "top -bn1",
			Type:        "monitoring",
			Status:      "completed",
			Output:      "top - 12:34:56 up 100 days,  2:34,  1 user,  load average: 0.45, 0.50, 0.55\nTasks: 123 total,   1 running, 122 sleeping,   0 stopped,   0 zombie\n...",
			ExitCode:    0,
			Duration:    1800,
			ExecutedAt:  time.Now(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}

	for _, command := range commands {
		if err := f.db.Create(command).Error; err != nil {
			return fmt.Errorf("failed to create command %s: %w", command.ID, err)
		}
	}

	return nil
}

// CreateAuditLogs creates test audit logs
func (f *TestDataFactory) CreateAuditLogs() error {
	auditLogs := []*domain.AuditLog{
		{
			UserID:    "1",
			Action:    "user.login",
			Resource:  "auth",
			ResourceID: "1",
			Details:   map[string]interface{}{
				"username": "admin",
				"ip":       "192.168.1.100",
				"method":   "password",
			},
			Timestamp: time.Now(),
		},
		{
			UserID:    "1",
			Action:    "device.connect",
			Resource:  "device",
			ResourceID: "device-001",
			Details:   map[string]interface{}{
				"device_id": "device-001",
				"ip":        "192.168.1.1",
				"port":      22,
				"type":      "ssh",
			},
			Timestamp: time.Now(),
		},
		{
			UserID:    "1",
			Action:    "command.execute",
			Resource:  "command",
			ResourceID: "cmd-001",
			Details:   map[string]interface{}{
				"command_id": "cmd-001",
				"device_id":  "device-001",
				"command":    "show running-config",
				"duration":   2500,
			},
			Timestamp: time.Now(),
		},
		{
			UserID:    "2",
			Action:    "device.connect",
			Resource:  "device",
			ResourceID: "device-002",
			Details:   map[string]interface{}{
				"device_id": "device-002",
				"ip":        "192.168.1.2",
				"port":      22,
				"type":      "ssh",
			},
			Timestamp: time.Now(),
		},
		{
			UserID:    "2",
			Action:    "command.execute",
			Resource:  "command",
			ResourceID: "cmd-003",
			Details:   map[string]interface{}{
				"command_id": "cmd-003",
				"device_id":  "device-003",
				"command":    "get system status",
				"error":      "Connection timeout",
			},
			Timestamp: time.Now(),
		},
	}

	for _, log := range auditLogs {
		if err := f.db.Create(log).Error; err != nil {
			return fmt.Errorf("failed to create audit log %s: %w", log.ID, err)
		}
	}

	return nil
}

// CreateUser creates a single test user
func (f *TestDataFactory) CreateUser(username, email, role string) (*domain.User, error) {
	user := &domain.User{
		Username:     username,
		Email:        email,
		PasswordHash:  "$2a$10$N9qo8uLOickgx2ZMRZoMy.Mrq5f8j2v5J/6JkFzT9J1J1J1J1J1J1", // "password"
		Role:         role,
		FirstName:    strings.Title(username),
		LastName:     "User",
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := f.db.Create(user).Error; err != nil {
		return nil, fmt.Errorf("failed to create user %s: %w", username, err)
	}

	return user, nil
}

// CreateDevice creates a single test device
func (f *TestDataFactory) CreateDevice(name, ip string, port int, deviceType string) (*domain.Device, error) {
	f.count++
	device := &domain.Device{
		ID:           fmt.Sprintf("device-%03d", f.count),
		Name:         name,
		IP:           ip,
		Port:         port,
		Type:         deviceType,
		Username:     "admin",
		Password:     "password123",
		Status:       "disconnected",
		Location:     "Test Location",
		Description:  "Test device for testing purposes",
		OSVersion:    "Test OS 1.0",
		Model:        "Test Model",
		SerialNumber: fmt.Sprintf("TEST%06d", f.count),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := f.db.Create(device).Error; err != nil {
		return nil, fmt.Errorf("failed to create device %s: %w", device.ID, err)
	}

	return device, nil
}

// CreateCommand creates a single test command
func (f *TestDataFactory) CreateCommand(deviceID, userID, command, cmdType string) (*domain.Command, error) {
	f.count++
	cmd := &domain.Command{
		ID:         fmt.Sprintf("cmd-%03d", f.count),
		DeviceID:   deviceID,
		UserID:     userID,
		Command:    command,
		Type:       cmdType,
		Status:     "pending",
		ExitCode:   0,
		Duration:   0,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := f.db.Create(cmd).Error; err != nil {
		return nil, fmt.Errorf("failed to create command %s: %w", cmd.ID, err)
	}

	return cmd, nil
}

// CreateAuditLog creates a single test audit log
func (f *TestDataFactory) CreateAuditLog(userID, action, resource, resourceID string, details map[string]interface{}) (*domain.AuditLog, error) {
	log := &domain.AuditLog{
		UserID:     userID,
		Action:     action,
		Resource:   resource,
		ResourceID: resourceID,
		Details:    details,
		Timestamp:  time.Now(),
	}

	if err := f.db.Create(log).Error; err != nil {
		return nil, fmt.Errorf("failed to create audit log: %w", err)
	}

	return log, nil
}

// RandomString generates a random string of given length
func (f *TestDataFactory) RandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[f.rand.Intn(len(charset))]
	}
	return string(b)
}

// RandomIP generates a random IP address
func (f *TestDataFactory) RandomIP() string {
	return fmt.Sprintf("192.168.%d.%d", f.rand.Intn(255)+1, f.rand.Intn(255)+1)
}

// RandomPort generates a random port number
func (f *TestDataFactory) RandomPort() int {
	return f.rand.Intn(9000) + 1000
}

// RandomDeviceType returns a random device type
func (f *TestDataFactory) RandomDeviceType() string {
	types := []string{"ssh", "telnet", "snmp"}
	return types[f.rand.Intn(len(types))]
}

// RandomCommand returns a random command
func (f *TestDataFactory) RandomCommand() string {
	commands := []string{
		"show running-config",
		"show interface status",
		"show version",
		"show ip route",
		"show vlan brief",
		"show clock",
		"show memory statistics",
		"show cpu history",
		"show log",
		"ping 8.8.8.8",
		"traceroute 8.8.8.8",
		"show arp",
		"show mac address-table",
		"show cdp neighbors",
		"show inventory",
	}
	return commands[f.rand.Intn(len(commands))]
}

// RandomUser returns a random user ID
func (f *TestDataFactory) RandomUser() string {
	users := []string{"1", "2", "3"}
	return users[f.rand.Intn(len(users))]
}

// CleanupAll cleans up all test data
func (f *TestDataFactory) CleanupAll() error {
	// Get all table names
	var tables []string
	if err := f.db.Raw(
		"SELECT table_name FROM information_schema.tables WHERE table_schema = 'public' AND table_type = 'BASE TABLE'",
	).Scan(&tables).Error; err != nil {
		return fmt.Errorf("could not get table names: %w", err)
	}

	// Truncate all tables except migrations
	for _, table := range tables {
		if table == "schema_migrations" {
			continue
		}
		if err := f.db.Exec("TRUNCATE TABLE " + table + " CASCADE").Error; err != nil {
			return fmt.Errorf("could not truncate table %s: %w", table, err)
		}
	}

	return nil
}