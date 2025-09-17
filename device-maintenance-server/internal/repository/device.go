package repository

import (
	"context"

	"device-maintenance-server/internal/domain"
)

type DeviceRepository interface {
	Create(ctx context.Context, device *domain.Device) error
	GetByID(ctx context.Context, id string) (*domain.Device, error)
	Update(ctx context.Context, device *domain.Device) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context) ([]*domain.Device, error)
	FindByIP(ctx context.Context, ip string) (*domain.Device, error)
	GetConnectedDevices(ctx context.Context) ([]*domain.Device, error)
}

type CommandRepository interface {
	Create(ctx context.Context, command *domain.Command) error
	GetByID(ctx context.Context, id string) (*domain.Command, error)
	Update(ctx context.Context, command *domain.Command) error
	ListByDevice(ctx context.Context, deviceID string) ([]*domain.Command, error)
	GetRecentCommands(ctx context.Context, limit int) ([]*domain.Command, error)
}

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id string) (*domain.User, error)
	GetByUsername(ctx context.Context, username string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context) ([]*domain.User, error)
	ValidateCredentials(ctx context.Context, username, password string) (*domain.User, error)
}