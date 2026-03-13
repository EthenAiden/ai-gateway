package model

import (
	"time"

	"gorm.io/gorm"
)

// RequestLog 请求日志模型
type RequestLog struct {
	ID           uint           `gorm:"primarykey" json:"id"`
	TraceID      string         `gorm:"index;size:64" json:"trace_id"`
	UserID       string         `gorm:"index;size:64" json:"user_id"`
	TaskType     string         `gorm:"size:32" json:"task_type"` // text, image, agent, inpainting
	ModelName    string         `gorm:"size:64" json:"model_name"`
	Endpoint     string         `gorm:"size:256" json:"endpoint"`
	TokensUsed   int            `json:"tokens_used"`
	Duration     int64          `json:"duration"` // 毫秒
	Status       string         `gorm:"size:32" json:"status"` // success, failed, timeout
	ErrorMessage string         `gorm:"type:text" json:"error_message,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// TaskRecord 任务记录模型
type TaskRecord struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	TaskID      string         `gorm:"uniqueIndex;size:64" json:"task_id"`
	TraceID     string         `gorm:"index;size:64" json:"trace_id"`
	TaskType    string         `gorm:"size:32" json:"task_type"`
	Status      string         `gorm:"size:32" json:"status"` // pending, processing, completed, failed
	Priority    int            `json:"priority"`
	RetryCount  int            `json:"retry_count"`
	MaxRetry    int            `json:"max_retry"`
	Payload     string         `gorm:"type:text" json:"payload"`
	Result      string         `gorm:"type:text" json:"result,omitempty"`
	ErrorMsg    string         `gorm:"type:text" json:"error_msg,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	CompletedAt *time.Time     `json:"completed_at,omitempty"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// UserQuota 用户配额模型
type UserQuota struct {
	ID              uint           `gorm:"primarykey" json:"id"`
	UserID          string         `gorm:"uniqueIndex;size:64" json:"user_id"`
	DailyTokenLimit int            `json:"daily_token_limit"`
	TokensUsed      int            `json:"tokens_used"`
	ResetAt         time.Time      `json:"reset_at"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 指定表名
func (RequestLog) TableName() string {
	return "request_logs"
}

func (TaskRecord) TableName() string {
	return "task_records"
}

func (UserQuota) TableName() string {
	return "user_quotas"
}

