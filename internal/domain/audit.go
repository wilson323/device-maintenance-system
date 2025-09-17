package domain

import (
	"time"
)

type AuditLog struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	UserID    string    `json:"user_id" gorm:"index"`
	Action    string    `json:"action" gorm:"not null"`
	Resource  string    `json:"resource"`
	ResourceID string   `json:"resource_id"`
	Details   string    `json:"details" gorm:"type:text"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
	Result    string    `json:"result" gorm:"default:success"` // success, failed, error
	CreatedAt time.Time `json:"created_at"`
}

type SystemLog struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	Level     string    `json:"level" gorm:"not null"` // debug, info, warn, error
	Message   string    `json:"message" gorm:"type:text;not null"`
	Source    string    `json:"source"`
	DeviceID  *string   `json:"device_id" gorm:"index"`
	UserID    *string   `json:"user_id" gorm:"index"`
	Context   string    `json:"context" gorm:"type:text"`
	CreatedAt time.Time `json:"created_at"`
}

type Event struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	Type      string    `json:"type" gorm:"not null"` // device_connected, device_disconnected, command_executed, etc.
	DeviceID  *string   `json:"device_id" gorm:"index"`
	UserID    *string   `json:"user_id" gorm:"index"`
	Level     string    `json:"level" gorm:"default:info"` // debug, info, warn, error, critical
	Title     string    `json:"title" gorm:"not null"`
	Message   string    `json:"message" gorm:"type:text"`
	Data      string    `json:"data" gorm:"type:text"`
	IPAddress string    `json:"ip_address"`
	CreatedAt time.Time `json:"created_at"`
}