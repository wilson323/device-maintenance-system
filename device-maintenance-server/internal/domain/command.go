package domain

import (
	"time"
)

type Command struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	DeviceID    string    `json:"device_id"`
	Command     string    `json:"command"`
	Output      string    `json:"output"`
	ExitCode    int       `json:"exit_code"`
	Error       string    `json:"error"`
	Status      string    `json:"status"` // pending, running, completed, failed
	StartTime   time.Time `json:"start_time"`
	EndTime     *time.Time `json:"end_time,omitempty"`
	Duration    int64     `json:"duration_ms"`
	UserID      string    `json:"user_id"`
	CreatedAt   time.Time `json:"created_at"`
}

type ExecuteCommandRequest struct {
	DeviceID string `json:"device_id" binding:"required"`
	Command  string `json:"command" binding:"required"`
	Timeout  int    `json:"timeout,omitempty"`
}

type CommandResponse struct {
	ID        string    `json:"id"`
	DeviceID  string    `json:"device_id"`
	Command   string    `json:"command"`
	Output    string    `json:"output"`
	ExitCode  int       `json:"exit_code"`
	Error     string    `json:"error"`
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
}

type BatchCommandRequest struct {
	DeviceIDs []string `json:"device_ids"`
	Command   string   `json:"command"`
	Timeout   int      `json:"timeout,omitempty"`
}

type BatchCommandResponse struct {
	Results map[string]CommandResponse `json:"results"`
	Summary struct {
		Total     int    `json:"total"`
		Success   int    `json:"success"`
		Failed    int    `json:"failed"`
		Duration  int64  `json:"duration_ms"`
	} `json:"summary"`
}