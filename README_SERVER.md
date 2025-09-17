# Device Maintenance Server (Go Backend)

A comprehensive Go backend service for device management with real-time command execution, authentication, and monitoring capabilities.

## Features

- **Device Management**: Register, monitor, and control remote devices
- **Command Execution**: Queue and execute commands on devices with worker pools
- **Real-time Communication**: WebSocket support for live updates
- **Authentication**: JWT-based authentication and authorization
- **Database Integration**: PostgreSQL with GORM ORM
- **Caching Layer**: Redis for high-performance caching
- **gRPC & REST APIs**: High-performance dual API support
- **Audit Logging**: Comprehensive audit trail for all operations
- **Monitoring**: System metrics and health monitoring

## Architecture

The system follows Clean Architecture principles with clear separation of concerns:

```
├── cmd/                    # Application entry points
│   ├── api/              # Main API server
│   └── migration/        # Database migrations
├── internal/              # Private application code
│   ├── api/             # API layer (gRPC & REST)
│   ├── domain/          # Domain models and business logic
│   ├── infrastructure/   # External integrations (DB, Redis)
│   ├── repository/      # Data access layer
│   ├── service/         # Business logic services
│   └── pkg/            # Shared utilities
├── configs/             # Configuration files
├── migrations/          # Database migrations
├── logs/               # Application logs
└── proto/              # Protocol buffer definitions
```

## Quick Start

### Prerequisites

- Go 1.21 or higher
- Docker and Docker Compose
- PostgreSQL (if running locally)
- Redis (if running locally)

### Development Setup

1. **Install dependencies**
   ```bash
   go mod download
   go mod tidy
   ```

2. **Configure environment**
   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

3. **Start the application**
   ```bash
   # Option 1: Local development
   go run cmd/api/main.go

   # Option 2: Docker development
   docker-compose up -d
   ```

### Production Deployment

1. **Build the application**
   ```bash
   go build -o bin/api cmd/api/main.go
   ```

2. **Run migrations**
   ```bash
   go run cmd/migration/main.go
   ```

3. **Deploy with Docker**
   ```bash
   docker-compose -f docker-compose.prod.yml up -d
   ```

## Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `SERVER_PORT` | HTTP server port | 8080 |
| `GRPC_PORT` | gRPC server port | 9090 |
| `DB_HOST` | Database host | localhost |
| `DB_PORT` | Database port | 5432 |
| `DB_USER` | Database username | admin |
| `DB_PASSWORD` | Database password | secret |
| `DB_NAME` | Database name | device_maintenance |
| `REDIS_HOST` | Redis host | localhost |
| `REDIS_PORT` | Redis port | 6379 |
| `REDIS_PASSWORD` | Redis password | (empty) |
| `JWT_SECRET` | JWT signing secret | (generated) |
| `JWT_EXPIRY` | JWT token expiry | 24h |
| `LOG_LEVEL` | Logging level | info |
| `LOG_FORMAT` | Log format | text |
| `WORKERS` | Number of worker threads | 5 |
| `COMMAND_QUEUE_SIZE` | Command queue size | 100 |

## API Documentation

### REST API Endpoints

#### Authentication
- `POST /api/v1/auth/login` - User login
- `POST /api/v1/auth/register` - User registration
- `POST /api/v1/auth/refresh` - Refresh JWT token

#### Devices
- `GET /api/v1/devices` - List devices
- `POST /api/v1/devices` - Create device
- `GET /api/v1/devices/:id` - Get device details
- `PUT /api/v1/devices/:id` - Update device
- `DELETE /api/v1/devices/:id` - Delete device
- `POST /api/v1/devices/:id/connect` - Connect to device
- `POST /api/v1/devices/:id/disconnect` - Disconnect device

#### Commands
- `GET /api/v1/commands` - List commands
- `POST /api/v1/commands` - Create command
- `GET /api/v1/commands/:id` - Get command details
- `POST /api/v1/commands/:id/execute` - Execute command

#### WebSocket
- `WS /ws` - WebSocket connection for real-time updates

### gRPC Services

#### DeviceService
- `ConnectDevice` - Connect to a device
- `DisconnectDevice` - Disconnect from a device
- `GetDevice` - Get device information
- `ListDevices` - List all devices
- `ExecuteCommand` - Execute command on device

#### AuthService
- `Login` - User authentication
- `Register` - User registration
- `RefreshToken` - Refresh authentication token
- `ValidateToken` - Validate token

## Database Schema

### Core Tables
- `users` - User authentication and authorization
- `devices` - Device information and status
- `device_connections` - Active device connections
- `commands` - Command queue and history
- `audit_logs` - Audit trail for all operations
- `system_logs` - System event logs
- `events` - System events and notifications

## Security Features

- **JWT Authentication**: Secure token-based authentication
- **Password Hashing**: AES-256 encryption for sensitive data
- **Input Validation**: Comprehensive input sanitization
- **Audit Logging**: Complete audit trail for compliance
- **Rate Limiting**: Protection against brute force attacks
- **CORS**: Configurable cross-origin resource sharing

## Performance Features

- **Connection Pooling**: Database and Redis connection pooling
- **Caching**: Redis caching for frequently accessed data
- **Worker Pools**: Efficient command execution with worker pools
- **WebSocket Rooms**: Organized WebSocket broadcasting
- **Graceful Shutdown**: Proper cleanup and shutdown handling

## Development

### Build Commands
```bash
# Build the application
go build -o bin/api cmd/api/main.go

# Build migration tool
go build -o bin/migration cmd/migration/main.go

# Run tests
go test -v ./...

# Run linter
golangci-lint run
```

### Docker Commands
```bash
# Build Docker image
docker build -t device-maintenance-server .

# Start development environment
docker-compose up -d

# Start with management tools
docker-compose --profile tools up -d

# Run migrations
docker-compose up migration

# View logs
docker-compose logs -f api
```

## Testing

### Unit Tests
```bash
# Run all tests
go test -v ./...

# Run tests with coverage
go test -v -cover ./...

# Run specific package tests
go test -v ./internal/service/device
```

### Integration Tests
```bash
# Set up test environment
docker-compose --profile test up -d

# Run integration tests
go test -tags=integration ./...
```

## Monitoring

### Health Checks
- `GET /health` - Basic health check
- `GET /api/v1/health` - Detailed health status
- gRPC health check service

### Logging
- Structured logging with Logrus
- JSON format for production
- Log rotation and retention
- Request/response logging

### Metrics
- Prometheus metrics endpoint: `/metrics`
- Device connection metrics
- Command execution metrics
- System resource usage

## Troubleshooting

### Common Issues

1. **Database Connection Issues**
   - Check database connection parameters
   - Verify database is running
   - Check network connectivity

2. **Redis Connection Issues**
   - Verify Redis server is running
   - Check Redis connection parameters
   - Test Redis connectivity

3. **Port Conflicts**
   - Change ports in `.env` file
   - Check if ports are already in use
   - Verify firewall settings

### Debug Mode
Set `LOG_LEVEL=debug` in environment for verbose logging.

## License

This project is licensed under the MIT License.