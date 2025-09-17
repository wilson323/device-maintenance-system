package domain

import (
	"time"
)

type Device struct {
	ID           string    `json:"id" gorm:"primaryKey"`
	IP           string    `json:"ip" gorm:"not null"`
	Port         int       `json:"port"`
	Type         string    `json:"type" gorm:"not null"` // telnet, ssh
	Username     string    `json:"username"`
	Password     string    `json:"password"`
	Status       string    `json:"status" gorm:"default:'disconnected'"` // connected, disconnected, error
	DeviceName   string    `json:"device_name"`
	SerialNumber string    `json:"serial_number"`
	Model        string    `json:"model"`
	Firmware     string    `json:"firmware"`
	Location     string    `json:"location"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	LastSeen     time.Time `json:"last_seen"`
}

type DeviceConnection struct {
	DeviceID     string    `json:"device_id"`
	ConnectionID string    `json:"connection_id"`
	Type         string    `json:"type"`
	Host         string    `json:"host"`
	Port         int       `json:"port"`
	Status       string    `json:"status"`
	ConnectedAt  time.Time `json:"connected_at"`
	DisconnectedAt *time.Time `json:"disconnected_at,omitempty"`
}

type ConnectRequest struct {
	IP           string `json:"ip" binding:"required"`
	Port         int    `json:"port"`
	Type         string `json:"type" binding:"required,oneof=telnet ssh"`
	Username     string `json:"username"`
	Password     string `json:"password"`
	PasswordFile string `json:"password_file,omitempty"`
	Timeout      int    `json:"timeout,omitempty"`
}

type ConnectResponse struct {
	DeviceID     string `json:"device_id"`
	ConnectionID string `json:"connection_id"`
	Status       string `json:"status"`
	Message      string `json:"message"`
}

type DeviceStatus struct {
	DeviceID   string            `json:"device_id"`
	Status     string            `json:"status"`
	Metrics    map[string]string `json:"metrics"`
	Timestamp  time.Time         `json:"timestamp"`
}