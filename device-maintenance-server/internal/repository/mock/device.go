package mock

import (
	"context"
	"errors"

	"device-maintenance-server/internal/domain"
	"github.com/stretchr/testify/mock"
)

type DeviceRepository struct {
	mock.Mock
}

func (m *DeviceRepository) Create(ctx context.Context, device *domain.Device) error {
	args := m.Called(ctx, device)
	return args.Error(0)
}

func (m *DeviceRepository) GetByID(ctx context.Context, id string) (*domain.Device, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Device), args.Error(1)
}

func (m *DeviceRepository) Update(ctx context.Context, device *domain.Device) error {
	args := m.Called(ctx, device)
	return args.Error(0)
}

func (m *DeviceRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *DeviceRepository) List(ctx context.Context) ([]*domain.Device, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(0)
	}
	return args.Get(0).([]*domain.Device), args.Error(0)
}

func (m *DeviceRepository) FindByIP(ctx context.Context, ip string) (*domain.Device, error) {
	args := m.Called(ctx, ip)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Device), args.Error(1)
}

func (m *DeviceRepository) GetConnectedDevices(ctx context.Context) ([]*domain.Device, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(0)
	}
	return args.Get(0).([]*domain.Device), args.Error(0)
}

type CommandRepository struct {
	mock.Mock
}

func (m *CommandRepository) Create(ctx context.Context, command *domain.Command) error {
	args := m.Called(ctx, command)
	return args.Error(0)
}

func (m *CommandRepository) GetByID(ctx context.Context, id string) (*domain.Command, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Command), args.Error(1)
}

func (m *CommandRepository) Update(ctx context.Context, command *domain.Command) error {
	args := m.Called(ctx, command)
	return args.Error(0)
}

func (m *CommandRepository) ListByDevice(ctx context.Context, deviceID string) ([]*domain.Command, error) {
	args := m.Called(ctx, deviceID)
	if args.Get(0) == nil {
		return nil, args.Error(0)
	}
	return args.Get(0).([]*domain.Command), args.Error(0)
}

func (m *CommandRepository) GetRecentCommands(ctx context.Context, limit int) ([]*domain.Command, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(0)
	}
	return args.Get(0).([]*domain.Command), args.Error(0)
}

type UserRepository struct {
	mock.Mock
}

func (m *UserRepository) Create(ctx context.Context, user *domain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *UserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *UserRepository) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	args := m.Called(ctx, username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *UserRepository) Update(ctx context.Context, user *domain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *UserRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *UserRepository) List(ctx context.Context) ([]*domain.User, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(0)
	}
	return args.Get(0).([]*domain.User), args.Error(0)
}

func (m *UserRepository) ValidateCredentials(ctx context.Context, username, password string) (*domain.User, error) {
	args := m.Called(ctx, username, password)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}