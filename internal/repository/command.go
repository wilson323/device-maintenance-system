package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"device-maintenance-server/internal/domain"
	"device-maintenance-server/internal/infrastructure/cache"
	"device-maintenance-server/internal/pkg/errors"
)

type CommandRepository interface {
	Create(ctx context.Context, command *domain.Command) error
	GetByID(ctx context.Context, id string) (*domain.Command, error)
	List(ctx context.Context, filter CommandFilter) ([]*domain.Command, int64, error)
	Update(ctx context.Context, command *domain.Command) error
	Delete(ctx context.Context, id string) error
	GetByDeviceID(ctx context.Context, deviceID string, filter CommandFilter) ([]*domain.Command, int64, error)
	GetRunningCommands(ctx context.Context) ([]*domain.Command, error)
	UpdateStatus(ctx context.Context, commandID string, status string) error
	GetCommandHistory(ctx context.Context, deviceID string, limit int) ([]*domain.Command, error)
}

type CommandFilter struct {
	DeviceID    string
	Status      string
	Type        string
	UserID      string
	StartDate   time.Time
	EndDate     time.Time
	Search      string
	Offset      int
	Limit       int
	SortBy      string
	SortOrder   string
}

type commandRepository struct {
	db    *gorm.DB
	cache *cache.Cache
}

func NewCommandRepository(db *gorm.DB, cache *cache.Cache) CommandRepository {
	return &commandRepository{
		db:    db,
		cache: cache,
	}
}

func (r *commandRepository) Create(ctx context.Context, command *domain.Command) error {
	if err := r.db.WithContext(ctx).Create(command).Error; err != nil {
		return errors.Wrap(err, "failed to create command")
	}

	// Cache the command
	r.cache.SetJSON(ctx, cache.CommandKey(command.ID), command, time.Hour)
	return nil
}

func (r *commandRepository) GetByID(ctx context.Context, id string) (*domain.Command, error) {
	// Try cache first
	var command domain.Command
	if err := r.cache.GetJSON(ctx, cache.CommandKey(id), &command); err == nil {
		return &command, nil
	}

	// Cache miss, query database
	if err := r.db.WithContext(ctx).First(&command, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrNotFound
		}
		return nil, errors.Wrap(err, "failed to get command")
	}

	// Cache the result
	r.cache.SetJSON(ctx, cache.CommandKey(id), command, time.Hour)

	return &command, nil
}

func (r *commandRepository) List(ctx context.Context, filter CommandFilter) ([]*domain.Command, int64, error) {
	query := r.db.WithContext(ctx).Model(&domain.Command{})

	return r.listWithFilter(query, filter)
}

func (r *commandRepository) GetByDeviceID(ctx context.Context, deviceID string, filter CommandFilter) ([]*domain.Command, int64, error) {
	query := r.db.WithContext(ctx).Model(&domain.Command{}).Where("device_id = ?", deviceID)
	return r.listWithFilter(query, filter)
}

func (r *commandRepository) listWithFilter(query *gorm.DB, filter CommandFilter) ([]*domain.Command, int64, error) {
	// Apply filters
	if filter.DeviceID != "" {
		query = query.Where("device_id = ?", filter.DeviceID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Type != "" {
		query = query.Where("type = ?", filter.Type)
	}
	if filter.UserID != "" {
		query = query.Where("user_id = ?", filter.UserID)
	}
	if !filter.StartDate.IsZero() {
		query = query.Where("created_at >= ?", filter.StartDate)
	}
	if !filter.EndDate.IsZero() {
		query = query.Where("created_at <= ?", filter.EndDate)
	}
	if filter.Search != "" {
		query = query.Where("command ILIKE ?", "%"+filter.Search+"%")
	}

	// Get total count
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, errors.Wrap(err, "failed to count commands")
	}

	// Apply sorting
	if filter.SortBy != "" {
		order := filter.SortOrder
		if order == "" {
			order = "DESC"
		}
		query = query.Order(fmt.Sprintf("%s %s", filter.SortBy, order))
	} else {
		query = query.Order("created_at DESC")
	}

	// Apply pagination
	if filter.Limit > 0 {
		query = query.Offset(filter.Offset).Limit(filter.Limit)
	}

	var commands []*domain.Command
	if err := query.Find(&commands).Error; err != nil {
		return nil, 0, errors.Wrap(err, "failed to list commands")
	}

	return commands, total, nil
}

func (r *commandRepository) Update(ctx context.Context, command *domain.Command) error {
	if err := r.db.WithContext(ctx).Save(command).Error; err != nil {
		return errors.Wrap(err, "failed to update command")
	}

	// Update cache
	r.cache.SetJSON(ctx, cache.CommandKey(command.ID), command, time.Hour)
	return nil
}

func (r *commandRepository) Delete(ctx context.Context, id string) error {
	if err := r.db.WithContext(ctx).Delete(&domain.Command{}, "id = ?", id).Error; err != nil {
		return errors.Wrap(err, "failed to delete command")
	}

	// Remove from cache
	r.cache.Delete(ctx, cache.CommandKey(id))
	return nil
}

func (r *commandRepository) GetRunningCommands(ctx context.Context) ([]*domain.Command, error) {
	var commands []*domain.Command
	if err := r.db.WithContext(ctx).Where("status = ?", "running").Find(&commands).Error; err != nil {
		return nil, errors.Wrap(err, "failed to get running commands")
	}
	return commands, nil
}

func (r *commandRepository) UpdateStatus(ctx context.Context, commandID string, status string) error {
	now := time.Now()
	updates := map[string]interface{}{
		"status": status,
	}

	if status == "running" {
		updates["started_at"] = &now
	} else if status == "completed" || status == "failed" || status == "timeout" {
		updates["completed_at"] = &now
	}

	if err := r.db.WithContext(ctx).Model(&domain.Command{}).Where("id = ?", commandID).Updates(updates).Error; err != nil {
		return errors.Wrap(err, "failed to update command status")
	}

	// Update cache
	if command, err := r.GetByID(ctx, commandID); err == nil {
		r.cache.SetJSON(ctx, cache.CommandKey(commandID), command, time.Hour)
	}

	return nil
}

func (r *commandRepository) GetCommandHistory(ctx context.Context, deviceID string, limit int) ([]*domain.Command, error) {
	var commands []*domain.Command
	if err := r.db.WithContext(ctx).
		Where("device_id = ?", deviceID).
		Order("created_at DESC").
		Limit(limit).
		Find(&commands).Error; err != nil {
		return nil, errors.Wrap(err, "failed to get command history")
	}
	return commands, nil
}