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

type DeviceRepository interface {
	Create(ctx context.Context, device *domain.Device) error
	GetByID(ctx context.Context, id string) (*domain.Device, error)
	GetByIP(ctx context.Context, ip string) (*domain.Device, error)
	List(ctx context.Context, filter DeviceFilter) ([]*domain.Device, int64, error)
	Update(ctx context.Context, device *domain.Device) error
	Delete(ctx context.Context, id string) error
	GetConnection(ctx context.Context, deviceID string) (*domain.DeviceConnection, error)
	SaveConnection(ctx context.Context, connection *domain.DeviceConnection) error
	UpdateStatus(ctx context.Context, deviceID string, status string) error
	GetMetrics(ctx context.Context, deviceID string) (*domain.DeviceMetrics, error)
	UpdateMetrics(ctx context.Context, deviceID string, metrics *domain.DeviceMetrics) error
}

type DeviceFilter struct {
	Status         string
	ConnectionType string
	Search         string
	Offset         int
	Limit          int
	SortBy         string
	SortOrder      string
}

type deviceRepository struct {
	db    *gorm.DB
	cache *cache.Cache
}

func NewDeviceRepository(db *gorm.DB, cache *cache.Cache) DeviceRepository {
	return &deviceRepository{
		db:    db,
		cache: cache,
	}
}

func (r *deviceRepository) Create(ctx context.Context, device *domain.Device) error {
	if err := r.db.WithContext(ctx).Create(device).Error; err != nil {
		return errors.Wrap(err, "failed to create device")
	}

	// Cache the device
	r.cache.SetJSON(ctx, cache.DeviceKey(device.ID), device, time.Hour)
	return nil
}

func (r *deviceRepository) GetByID(ctx context.Context, id string) (*domain.Device, error) {
	// Try cache first
	var device domain.Device
	if err := r.cache.GetJSON(ctx, cache.DeviceKey(id), &device); err == nil {
		return &device, nil
	}

	// Cache miss, query database
	if err := r.db.WithContext(ctx).First(&device, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrDeviceNotFound
		}
		return nil, errors.Wrap(err, "failed to get device")
	}

	// Cache the result
	r.cache.SetJSON(ctx, cache.DeviceKey(id), device, time.Hour)

	return &device, nil
}

func (r *deviceRepository) GetByIP(ctx context.Context, ip string) (*domain.Device, error) {
	var device domain.Device
	if err := r.db.WithContext(ctx).Where("ip = ?", ip).First(&device).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrDeviceNotFound
		}
		return nil, errors.Wrap(err, "failed to get device by IP")
	}
	return &device, nil
}

func (r *deviceRepository) List(ctx context.Context, filter DeviceFilter) ([]*domain.Device, int64, error) {
	query := r.db.WithContext(ctx).Model(&domain.Device{})

	// Apply filters
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.ConnectionType != "" {
		query = query.Where("connection_type = ?", filter.ConnectionType)
	}
	if filter.Search != "" {
		query = query.Where("device_name ILIKE ? OR ip ILIKE ? OR hostname ILIKE ?",
			"%"+filter.Search+"%", "%"+filter.Search+"%", "%"+filter.Search+"%")
	}

	// Get total count
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, errors.Wrap(err, "failed to count devices")
	}

	// Apply sorting
	if filter.SortBy != "" {
		order := filter.SortOrder
		if order == "" {
			order = "ASC"
		}
		query = query.Order(fmt.Sprintf("%s %s", filter.SortBy, order))
	} else {
		query = query.Order("created_at DESC")
	}

	// Apply pagination
	if filter.Limit > 0 {
		query = query.Offset(filter.Offset).Limit(filter.Limit)
	}

	var devices []*domain.Device
	if err := query.Find(&devices).Error; err != nil {
		return nil, 0, errors.Wrap(err, "failed to list devices")
	}

	return devices, total, nil
}

func (r *deviceRepository) Update(ctx context.Context, device *domain.Device) error {
	if err := r.db.WithContext(ctx).Save(device).Error; err != nil {
		return errors.Wrap(err, "failed to update device")
	}

	// Update cache
	r.cache.SetJSON(ctx, cache.DeviceKey(device.ID), device, time.Hour)
	return nil
}

func (r *deviceRepository) Delete(ctx context.Context, id string) error {
	if err := r.db.WithContext(ctx).Delete(&domain.Device{}, "id = ?", id).Error; err != nil {
		return errors.Wrap(err, "failed to delete device")
	}

	// Remove from cache
	r.cache.Delete(ctx, cache.DeviceKey(id))
	return nil
}

func (r *deviceRepository) GetConnection(ctx context.Context, deviceID string) (*domain.DeviceConnection, error) {
	var connection domain.DeviceConnection
	if err := r.db.WithContext(ctx).Where("device_id = ? AND is_active = ?", deviceID, true).First(&connection).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrDeviceNotFound
		}
		return nil, errors.Wrap(err, "failed to get device connection")
	}
	return &connection, nil
}

func (r *deviceRepository) SaveConnection(ctx context.Context, connection *domain.DeviceConnection) error {
	if err := r.db.WithContext(ctx).Save(connection).Error; err != nil {
		return errors.Wrap(err, "failed to save device connection")
	}
	return nil
}

func (r *deviceRepository) UpdateStatus(ctx context.Context, deviceID string, status string) error {
	if err := r.db.WithContext(ctx).Model(&domain.Device{}).Where("id = ?", deviceID).Update("status", status).Error; err != nil {
		return errors.Wrap(err, "failed to update device status")
	}

	// Update cache status
	r.cache.Set(ctx, cache.DeviceStatusKey(deviceID), status, time.Hour)
	return nil
}

func (r *deviceRepository) GetMetrics(ctx context.Context, deviceID string) (*domain.DeviceMetrics, error) {
	// Try cache first
	var metrics domain.DeviceMetrics
	if err := r.cache.GetJSON(ctx, cache.DeviceMetricsKey(deviceID), &metrics); err == nil {
		return &metrics, nil
	}

	// Cache miss, query database
	var device domain.Device
	if err := r.db.WithContext(ctx).Select("metrics").First(&device, "id = ?", deviceID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrDeviceNotFound
		}
		return nil, errors.Wrap(err, "failed to get device metrics")
	}

	if device.Metrics == nil {
		return &domain.DeviceMetrics{}, nil
	}

	// Cache the result
	r.cache.SetJSON(ctx, cache.DeviceMetricsKey(deviceID), device.Metrics, 5*time.Minute)

	return device.Metrics, nil
}

func (r *deviceRepository) UpdateMetrics(ctx context.Context, deviceID string, metrics *domain.DeviceMetrics) error {
	if err := r.db.WithContext(ctx).Model(&domain.Device{}).Where("id = ?", deviceID).Update("metrics", metrics).Error; err != nil {
		return errors.Wrap(err, "failed to update device metrics")
	}

	// Update cache
	r.cache.SetJSON(ctx, cache.DeviceMetricsKey(deviceID), metrics, 5*time.Minute)
	return nil
}