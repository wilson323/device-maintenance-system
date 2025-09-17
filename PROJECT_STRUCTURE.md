# Device Maintenance System - Architecture Implementation

## 📁 Project Structure

### Client Application (Electron + React + TypeScript)
```
device-maintenance-client/
├── src/
│   ├── main/                    # Electron Main Process
│   │   ├── index.ts             # Main entry point
│   │   ├── ipc/
│   │   │   ├── handlers.ts      # IPC message handlers
│   │   │   └── types.ts         # IPC type definitions
│   │   ├── services/
│   │   │   ├── connection.ts    # Connection management
│   │   │   ├── encryption.ts    # AES encryption service
│   │   │   ├── storage.ts       # Local storage service
│   │   │   └── websocket.ts     # WebSocket client
│   │   ├── windows/
│   │   │   ├── main-window.ts   # Main window management
│   │   │   └── window-manager.ts # Window controller
│   │   └── config/
│   │       └── app-config.ts    # Application configuration
│   ├── renderer/                 # React Renderer Process
│   │   ├── App.tsx              # React application root
│   │   ├── components/
│   │   │   ├── Layout/
│   │   │   │   ├── Sidebar.tsx
│   │   │   │   ├── Header.tsx
│   │   │   │   └── MainLayout.tsx
│   │   │   ├── Common/
│   │   │   │   ├── Button.tsx
│   │   │   │   ├── Input.tsx
│   │   │   │   ├── Modal.tsx
│   │   │   │   └── Table.tsx
│   │   │   ├── Charts/
│   │   │   │   ├── LineChart.tsx
│   │   │   │   ├── BarChart.tsx
│   │   │   │   └── RealtimeChart.tsx
│   │   │   └── Forms/
│   │   │       ├── DeviceForm.tsx
│   │   │       ├── CommandForm.tsx
│   │   │       └── UpgradeForm.tsx
│   │   ├── modules/
│   │   │   ├── DeviceManagement/
│   │   │   │   ├── DeviceList.tsx
│   │   │   │   ├── DeviceDetail.tsx
│   │   │   │   ├── AddDevice.tsx
│   │   │   │   └── index.ts
│   │   │   ├── NetworkDiagnosis/
│   │   │   │   ├── DiagnosisPanel.tsx
│   │   │   │   ├── PingTest.tsx
│   │   │   │   └── Traceroute.tsx
│   │   │   ├── ServiceMonitoring/
│   │   │   │   ├── ServiceDashboard.tsx
│   │   │   │   ├── ServiceList.tsx
│   │   │   │   └── ServiceMetrics.tsx
│   │   │   └── SystemUpgrade/
│   │   │       ├── UpgradeManager.tsx
│   │   │       ├── FirmwareUpload.tsx
│   │   │       └── UpgradeHistory.tsx
│   │   ├── hooks/
│   │   │   ├── useDeviceConnection.ts
│   │   │   ├── useWebSocket.ts
│   │   │   ├── useDebounce.ts
│   │   │   └── useLocalStorage.ts
│   │   ├── services/
│   │   │   ├── api/
│   │   │   │   ├── deviceService.ts
│   │   │   │   ├── commandService.ts
│   │   │   │   └── upgradeService.ts
│   │   │   └── grpc/
│   │   │       ├── deviceClient.ts
│   │   │       └── grpcClient.ts
│   │   ├── stores/
│   │   │   ├── deviceStore.ts
│   │   │   ├── appStore.ts
│   │   │   └── settingsStore.ts
│   │   ├── utils/
│   │   │   ├── validation.ts
│   │   │   ├── formatting.ts
│   │   │   ├── encryption.ts
│   │   │   └── constants.ts
│   │   └── types/
│   │       ├── device.ts
│   │       ├── command.ts
│   │       ├── api.ts
│   │       └── common.ts
│   ├── shared/
│   │   ├── constants/
│   │   │   ├── app.ts
│   │   │   └── network.ts
│   │   ├── protocols/
│   │   │   ├── grpc.ts
│   │   │   └── websocket.ts
│   │   └── types/
│   │       └── shared.ts
│   └── preload/
│       ├── index.ts
│       └── api.ts
├── public/
│   ├── index.html
│   ├── favicon.ico
│   └── assets/
├── assets/
│   ├── icons/
│   └── images/
├── config/
│   ├── webpack.config.ts
│   ├── electron-builder.yml
│   └── env-config.ts
├── package.json
├── tsconfig.json
└── .eslintrc.js
```

### Server Application (Go Microservices)
```
device-maintenance-server/
├── cmd/
│   ├── api/
│   │   └── main.go              # API Gateway service
│   ├── device-service/
│   │   └── main.go              # Device management service
│   ├── command-service/
│   │   └── main.go              # Command execution service
│   ├── upgrade-service/
│   │   └── main.go              # System upgrade service
│   ├── auth-service/
│   │   └── main.go              # Authentication service
│   ├── monitor-service/
│   │   └── main.go              # Monitoring service
│   └── migrate/
│       └── main.go              # Database migration tool
├── internal/
│   ├── api/
│   │   ├── grpc/
│   │   │   ├── server.go        # gRPC server setup
│   │   │   ├── middleware.go    # gRPC middleware
│   │   │   └── interceptors.go  # gRPC interceptors
│   │   ├── rest/
│   │   │   ├── server.go        # REST server setup
│   │   │   ├── routes.go        # Route definitions
│   │   │   └── middleware.go    # REST middleware
│   │   └── websocket/
│   │       ├── server.go        # WebSocket server
│   │       ├── hub.go           # WebSocket hub
│   │       └── client.go        # WebSocket client
│   ├── service/
│   │   ├── device/
│   │   │   ├── service.go       # Device service logic
│   │   │   ├── connection.go    # Device connection handling
│   │   │   └── monitor.go       # Device monitoring
│   │   ├── command/
│   │   │   ├── service.go       # Command service logic
│   │   │   ├── executor.go      # Command executor
│   │   │   ├── queue.go         # Command queue
│   │   │   └── parser.go        # Command output parser
│   │   ├── upgrade/
│   │   │   ├── service.go       # Upgrade service logic
│   │   │   ├── manager.go       # Upgrade manager
│   │   │   └── validator.go     # Firmware validator
│   │   ├── diagnostic/
│   │   │   ├── service.go       # Diagnostic service logic
│   │   │   ├── network.go       # Network diagnostic tools
│   │   │   └── analyzer.go      # Diagnostic analyzer
│   │   └── auth/
│   │       ├── service.go       # Auth service logic
│   │       ├── jwt.go           # JWT handling
│   │       └── password.go      # Password handling
│   ├── repository/
│   │   ├── device.go            # Device data access
│   │   ├── command.go           # Command history access
│   │   ├── user.go              # User data access
│   │   ├── upgrade.go           # Upgrade history access
│   │   └── audit.go             # Audit log access
│   ├── domain/
│   │   ├── device.go            # Device domain model
│   │   ├── command.go           # Command domain model
│   │   ├── user.go              # User domain model
│   │   ├── upgrade.go           # Upgrade domain model
│   │   └── audit.go             # Audit domain model
│   ├── infrastructure/
│   │   ├── database/
│   │   │   ├── postgres.go      # PostgreSQL connection
│   │   │   ├── redis.go         # Redis connection
│   │   │   ├── influxdb.go      # InfluxDB connection
│   │   │   └── migration.go     # Database migrations
│   │   ├── cache/
│   │   │   ├── redis.go         # Redis cache implementation
│   │   │   └── local.go          # Local cache implementation
│   │   ├── storage/
│   │   │   ├── minio.go          # MinIO storage implementation
│   │   │   └── local.go          # Local storage implementation
│   │   ├── mq/
│   │   │   ├── rabbitmq.go       # RabbitMQ implementation
│   │   │   └── memory.go         # In-memory queue
│   │   └── network/
│   │       ├── telnet.go         # Telnet client
│   │       ├── ssh.go           # SSH client
│   │       └── pool.go          # Connection pool
│   └── pkg/
│       ├── logger/
│       │   ├── logger.go        # Logger interface
│       │   ├── zap.go           # Zap logger implementation
│       │   └── middleware.go    # Logging middleware
│       ├── errors/
│       │   ├── errors.go        # Custom error types
│       │   └── handler.go       # Error handler
│       ├── utils/
│       │   ├── crypto.go        # Cryptographic utilities
│       │   ├── validator.go     # Validation utilities
│       │   └── time.go          # Time utilities
│       ├── metrics/
│       │   ├── metrics.go       # Metrics collection
│       │   └── prometheus.go    # Prometheus metrics
│       └── config/
│           ├── config.go        # Configuration management
│           └── loader.go        # Config loader
├── api/
│   ├── proto/
│   │   ├── device.proto         # Device service protobuf
│   │   ├── command.proto        # Command service protobuf
│   │   ├── upgrade.proto        # Upgrade service protobuf
│   │   └── auth.proto           # Auth service protobuf
│   └── openapi/
│       ├── device-api.yaml      # Device API spec
│       └── auth-api.yaml       # Auth API spec
├── configs/
│   ├── api.yaml                 # API service config
│   ├── database.yaml            # Database config
│   ├── redis.yaml              # Redis config
│   └── monitoring.yaml         # Monitoring config
├── deployments/
│   ├── docker/
│   │   ├── Dockerfile.api       # API service Dockerfile
│   │   ├── Dockerfile.device    # Device service Dockerfile
│   │   └── docker-compose.yml   # Docker Compose config
│   └── k8s/
│       ├── namespace.yaml       # Kubernetes namespace
│       ├── configmap.yaml       # Configuration map
│       ├── secret.yaml          # Kubernetes secrets
│       ├── deployment.yaml      # Service deployment
│       ├── service.yaml         # Service definition
│       ├── ingress.yaml         # Ingress configuration
│       └── hpa.yaml             # Horizontal pod autoscaler
├── scripts/
│   ├── build.sh                # Build script
│   ├── deploy.sh               # Deployment script
│   ├── migrate.sh              # Migration script
│   └── test.sh                 # Test script
├── tests/
│   ├── unit/
│   │   ├── device_test.go       # Device service tests
│   │   ├── command_test.go      # Command service tests
│   │   └── auth_test.go         # Auth service tests
│   ├── integration/
│   │   ├── api_test.go          # API integration tests
│   │   └── workflow_test.go     # Workflow tests
│   └── e2e/
│       └── device_workflow_test.go # End-to-end tests
├── go.mod
├── go.sum
├── Makefile
└── .golangci.yml
```

## 🏗️ Architecture Components

### 1. **Client Layer (Electron + React)**
- Cross-platform desktop application
- Real-time device monitoring
- Modern UI with responsive design
- Offline capabilities with local storage

### 2. **API Gateway Layer**
- Request routing and load balancing
- Authentication and authorization
- Rate limiting and request validation
- API version management

### 3. **Microservices Layer**
- **Device Service**: Device management and connection handling
- **Command Service**: Command execution and result processing
- **Upgrade Service**: Firmware upgrade management
- **Diagnostic Service**: Network diagnostic tools
- **Auth Service**: Authentication and authorization
- **Monitor Service**: System monitoring and metrics

### 4. **Data Layer**
- **PostgreSQL**: Primary relational database
- **Redis**: Caching and session management
- **InfluxDB**: Time-series data storage
- **MinIO**: Object storage for files and firmware

### 5. **Infrastructure Layer**
- **Docker**: Containerization
- **Kubernetes**: Container orchestration
- **Nginx**: Reverse proxy and load balancing
- **Prometheus**: Monitoring and alerting
- **Grafana**: Dashboard and visualization

## 🔄 Communication Flow

1. **Client ↔ API Gateway**: HTTPS/gRPC communication
2. **API Gateway ↔ Microservices**: gRPC internal communication
3. **Real-time Updates**: WebSocket connections
4. **Database Access**: Connection pooling with Redis cache
5. **File Storage**: MinIO object storage
6. **Monitoring**: Prometheus metrics collection