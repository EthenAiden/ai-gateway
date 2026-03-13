package repository

import (
	"context"
	"time"

	"ai-gateway/internal/model"

	"gorm.io/gorm"
)

// Repository 数据仓库
type Repository struct {
	db *gorm.DB
}

// NewRepository 创建数据仓库实例
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// CreateRequestLog 创建请求日志
func (r *Repository) CreateRequestLog(ctx context.Context, log *model.RequestLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

// GetRequestLogsByTraceID 根据TraceID查询请求日志
func (r *Repository) GetRequestLogsByTraceID(ctx context.Context, traceID string) ([]model.RequestLog, error) {
	var logs []model.RequestLog
	err := r.db.WithContext(ctx).Where("trace_id = ?", traceID).Find(&logs).Error
	return logs, err
}

// CreateTaskRecord 创建任务记录
func (r *Repository) CreateTaskRecord(ctx context.Context, task *model.TaskRecord) error {
	return r.db.WithContext(ctx).Create(task).Error
}

// UpdateTaskRecord 更新任务记录
func (r *Repository) UpdateTaskRecord(ctx context.Context, task *model.TaskRecord) error {
	return r.db.WithContext(ctx).Save(task).Error
}

// GetTaskByID 根据任务ID查询任务
func (r *Repository) GetTaskByID(ctx context.Context, taskID string) (*model.TaskRecord, error) {
	var task model.TaskRecord
	err := r.db.WithContext(ctx).Where("task_id = ?", taskID).First(&task).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// GetUserQuota 获取用户配额
func (r *Repository) GetUserQuota(ctx context.Context, userID string) (*model.UserQuota, error) {
	var quota model.UserQuota
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&quota).Error
	if err == gorm.ErrRecordNotFound {
		// 创建默认配额
		quota = model.UserQuota{
			UserID:          userID,
			DailyTokenLimit: 10000,
			TokensUsed:      0,
			ResetAt:         time.Now().Add(24 * time.Hour),
		}
		if err := r.db.WithContext(ctx).Create(&quota).Error; err != nil {
			return nil, err
		}
		return &quota, nil
	}
	return &quota, err
}

// UpdateUserQuota 更新用户配额
func (r *Repository) UpdateUserQuota(ctx context.Context, quota *model.UserQuota) error {
	return r.db.WithContext(ctx).Save(quota).Error
}

// IncrementTokenUsage 增加Token使用量
func (r *Repository) IncrementTokenUsage(ctx context.Context, userID string, tokens int) error {
	return r.db.WithContext(ctx).Model(&model.UserQuota{}).
		Where("user_id = ?", userID).
		Update("tokens_used", gorm.Expr("tokens_used + ?", tokens)).Error
}

