package domain

import (
	"time"
)

type Device struct {
	ID           string    `json:"id" gorm:"primaryKey"`
	IP           string    `json:"ip" gorm:"index;not null"`
	Hostname     string    `json:"hostname"`
	DeviceName   string    `json:"device_name"`
	SerialNumber string    `json:"serial_number"`
	Model        string    `json:"model"`
	Vendor       string    `json:"vendor"`
	Firmware     string    `json:"firmware"`
	Status       string    `json:"status" gorm:"default:offline"` // online, offline, connecting, error
	ConnectionType string  `json:"connection_type" gorm:"not null"` // telnet, ssh
	Port         int       `json:"port" gorm:"default:23"`
	Location     string    `json:"location"`
	Description  string    `json:"description"`
	Tags         []string  `json:"tags" gorm:"type:text[]"`
	Metrics      *DeviceMetrics `json:"metrics" gorm:"type:jsonb"`
	LastSeen     time.Time `json:"last_seen"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type DeviceMetrics struct {
	CPUUsage     float64 `json:"cpu_usage"`
	MemoryUsage  float64 `json:"memory_usage"`
	DiskUsage    float64 `json:"disk_usage"`
	Uptime       int64   `json:"uptime"`
	Temperature  float64 `json:"temperature"`
	NetworkIn    int64   `json:"network_in"`
	NetworkOut   int64   `json:"network_out"`
}

type DeviceConnection struct {
	ID         string    `json:"id" gorm:"primaryKey"`
	DeviceID   string    `json:"device_id" gorm:"index"`
	Username   string    `json:"username"`
	Password   string    `json:"password"` // Encrypted
	PasswordFile string  `json:"password_file"`
	IsActive   bool      `json:"is_active" gorm:"default:true"`
	LastUsed   time.Time `json:"last_used"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type ConnectRequest struct {
	IP             string `json:"ip" binding:"required"`
	ConnectionType string `json:"connection_type" binding:"required,oneof=telnet ssh"`
	Port           int    `json:"port"`
	Username       string `json:"username" binding:"required"`
	Password       string `json:"password"`
	PasswordFile   string `json:"password_file"`
	Timeout        int    `json:"timeout" default:"30"`
}

type ConnectResponse struct {
	DeviceID string `json:"device_id"`
	Status   string `json:"status"`
	Message  string `json:"message"`
}

type DeviceStatus struct {
	DeviceID   string         `json:"device_id"`
	Status     string         `json:"status"`
	Metrics    *DeviceMetrics `json:"metrics"`
	LastSeen   time.Time      `json:"last_seen"`
	IsConnected bool          `json:"is_connected"`
}