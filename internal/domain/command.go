package domain

import (
	"time"
)

type Command struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	DeviceID    string    `json:"device_id" gorm:"index"`
	Command     string    `json:"command" gorm:"not null"`
	Type        string    `json:"type" gorm:"default:shell"` // shell, script, diagnostic
	Status      string    `json:"status" gorm:"default:pending"` // pending, running, completed, failed, timeout
	Output      string    `json:"output" gorm:"type:text"`
	Error       string    `json:"error"`
	ExitCode    int       `json:"exit_code"`
	Duration    int64     `json:"duration"` // milliseconds
	Timeout     int       `json:"timeout" gorm:"default:30"`
	Priority    int       `json:"priority" gorm:"default:1"`
	UserID      string    `json:"user_id"`
	IPAddress   string    `json:"ip_address"`
	StartedAt   *time.Time `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CommandResult struct {
	ID          string    `json:"id"`
	DeviceID    string    `json:"device_id"`
	Command     string    `json:"command"`
	Output      string    `json:"output"`
	Error       string    `json:"error"`
	ExitCode    int       `json:"exit_code"`
	Duration    int64     `json:"duration"`
	Status      string    `json:"status"`
	Timestamp   time.Time `json:"timestamp"`
}

type ExecuteCommandRequest struct {
	DeviceID string `json:"device_id" binding:"required"`
	Command  string `json:"command" binding:"required"`
	Timeout  int    `json:"timeout" default:"30"`
	Type     string `json:"type" default:"shell"`
	Priority int    `json:"priority" default:"1"`
}

type ExecuteCommandResponse struct {
	CommandID string `json:"command_id"`
	Status    string `json:"status"`
	Message   string `json:"message"`
}

type BatchCommandRequest struct {
	DeviceIDs []string `json:"device_ids" binding:"required"`
	Command   string   `json:"command" binding:"required"`
	Timeout   int      `json:"timeout" default:"30"`
	Type      string   `json:"type" default:"shell"`
	Priority  int      `json:"priority" default:"1"`
}

type BatchCommandResponse struct {
	BatchID   string           `json:"batch_id"`
	Results   []CommandResult  `json:"results"`
	Total     int              `json:"total"`
	Success   int              `json:"success"`
	Failed    int              `json:"failed"`
}

type CommandQueue struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"not null"`
	Commands  []Command `json:"commands" gorm:"foreignKey:QueueID"`
	Status    string    `json:"status" gorm:"default:pending"`
	Progress  int       `json:"progress" gorm:"default:0"`
	Total     int       `json:"total"`
	UserID    string    `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}