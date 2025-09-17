# API Contracts and Interfaces

## 📡 API Overview

The system provides multiple API interfaces:
- **gRPC**: High-performance internal service communication
- **REST API**: External client communication
- **WebSocket**: Real-time bidirectional communication

---

## 🔄 gRPC Service Definitions

### 1. Device Service

#### Device.proto
```protobuf
syntax = "proto3";

package api.device.v1;

import "google/protobuf/timestamp.proto";
import "google/protobuf/empty.proto";

option go_package = "device-maintenance-server/api/proto;api";

// Device Service
service DeviceService {
    // Device Management
    rpc CreateDevice(CreateDeviceRequest) returns (DeviceResponse);
    rpc GetDevice(GetDeviceRequest) returns (DeviceResponse);
    rpc ListDevices(ListDevicesRequest) returns (ListDevicesResponse);
    rpc UpdateDevice(UpdateDeviceRequest) returns (DeviceResponse);
    rpc DeleteDevice(DeleteDeviceRequest) returns (google.protobuf.Empty);

    // Device Connection
    rpc ConnectDevice(ConnectDeviceRequest) returns (ConnectionResponse);
    rpc DisconnectDevice(DisconnectDeviceRequest) returns (DisconnectDeviceResponse);
    rpc TestConnection(TestConnectionRequest) returns (TestConnectionResponse);

    // Device Status
    rpc GetDeviceStatus(GetDeviceStatusRequest) returns (DeviceStatusResponse);
    rpc StreamDeviceStatus(StreamDeviceStatusRequest) returns (stream DeviceStatusUpdate);

    // Device Discovery
    rpc DiscoverNetwork(DiscoverNetworkRequest) returns (DiscoverNetworkResponse);
    rpc PingDevices(PingDevicesRequest) returns (PingDevicesResponse);
}

// Device Messages
message Device {
    string id = 1;
    string name = 2;
    string ip_address = 3;
    string mac_address = 4;
    string device_type = 5;
    string model = 6;
    string serial_number = 7;
    string firmware_version = 8;
    string location = 9;
    string description = 10;
    string connection_type = 11;
    int32 connection_port = 12;
    string status = 13;
    google.protobuf.Timestamp last_seen = 14;
    string created_by = 15;
    google.protobuf.Timestamp created_at = 16;
    google.protobuf.Timestamp updated_at = 17;
}

message ConnectionConfig {
    string username = 1;
    string password = 2;
    bool use_password_file = 3;
    string password_file_path = 4;
    int32 timeout = 5;
    int32 retry_count = 6;
}

message CreateDeviceRequest {
    Device device = 1;
    ConnectionConfig connection_config = 2;
}

message GetDeviceRequest {
    string device_id = 1;
}

message ListDevicesRequest {
    int32 page = 1;
    int32 limit = 2;
    string device_type = 3;
    string status = 4;
    string search = 5;
}

message ListDevicesResponse {
    repeated Device devices = 1;
    int32 total = 2;
    int32 page = 3;
    int32 limit = 4;
}

message UpdateDeviceRequest {
    string device_id = 1;
    Device device = 2;
}

message DeleteDeviceRequest {
    string device_id = 1;
}

message DeviceResponse {
    Device device = 1;
}

// Connection Messages
message ConnectDeviceRequest {
    string device_id = 1;
    ConnectionConfig connection_config = 2;
}

message ConnectionResponse {
    string connection_id = 1;
    string device_id = 2;
    string status = 3;
    string message = 4;
}

message DisconnectDeviceRequest {
    string device_id = 1;
}

message DisconnectDeviceResponse {
    string device_id = 1;
    string status = 2;
    string message = 3;
}

message TestConnectionRequest {
    string device_id = 1;
    ConnectionConfig connection_config = 2;
}

message TestConnectionResponse {
    bool success = 1;
    string message = 2;
    int32 latency = 3;
}

// Status Messages
message GetDeviceStatusRequest {
    string device_id = 1;
}

message DeviceStatusResponse {
    string device_id = 1;
    string status = 2;
    DeviceMetrics metrics = 3;
    google.protobuf.Timestamp timestamp = 4;
}

message DeviceMetrics {
    double cpu_usage = 1;
    double memory_usage = 2;
    double disk_usage = 3;
    int32 uptime = 4;
    double temperature = 5;
    map<string, string> custom_metrics = 6;
}

message StreamDeviceStatusRequest {
    string device_id = 1;
}

message DeviceStatusUpdate {
    string device_id = 1;
    string status = 2;
    DeviceMetrics metrics = 3;
    google.protobuf.Timestamp timestamp = 4;
}

// Discovery Messages
message DiscoverNetworkRequest {
    string subnet = 1;
    repeated string ports = 2;
    int32 timeout = 3;
}

message DiscoveredDevice {
    string ip_address = 1;
    string mac_address = 2;
    string device_type = 3;
    int32 port = 4;
    string status = 5;
}

message DiscoverNetworkResponse {
    repeated DiscoveredDevice devices = 1;
    int32 total = 2;
}

message PingDevicesRequest {
    repeated string device_ids = 1;
}

message PingResult {
    string device_id = 1;
    bool success = 2;
    int32 latency = 3;
    string error = 4;
}

message PingDevicesResponse {
    repeated PingResult results = 1;
}
```

### 2. Command Service

#### Command.proto
```protobuf
syntax = "proto3";

package api.command.v1;

import "google/protobuf/timestamp.proto";
import "google/protobuf/empty.proto";

option go_package = "device-maintenance-server/api/proto;api";

service CommandService {
    // Command Execution
    rpc ExecuteCommand(ExecuteCommandRequest) returns (stream CommandResponse);
    rpc ExecuteBatchCommands(ExecuteBatchCommandsRequest) returns (stream BatchCommandResponse);
    rpc GetCommandHistory(GetCommandHistoryRequest) returns (CommandHistoryResponse);
    rpc CancelCommand(CancelCommandRequest) returns (CancelCommandResponse);

    // Command Templates
    rpc CreateCommandTemplate(CreateCommandTemplateRequest) returns (CommandTemplateResponse);
    rpc GetCommandTemplate(GetCommandTemplateRequest) returns (CommandTemplateResponse);
    rpc ListCommandTemplates(ListCommandTemplatesRequest) returns (ListCommandTemplatesResponse);

    // Command Scheduling
    rpc ScheduleCommand(ScheduleCommandRequest) returns (ScheduleCommandResponse);
    rpc GetScheduledCommands(GetScheduledCommandsRequest) returns (ScheduledCommandsResponse);
}

message ExecuteCommandRequest {
    string device_id = 1;
    string command = 2;
    int32 timeout = 3;
    string working_directory = 4;
    map<string, string> environment = 5;
}

message CommandResponse {
    string command_id = 1;
    string device_id = 2;
    string command = 3;
    string output = 4;
    int32 exit_code = 5;
    string status = 6;
    string error = 7;
    google.protobuf.Timestamp timestamp = 8;
    int32 execution_time = 9;
}

message ExecuteBatchCommandsRequest {
    repeated string device_ids = 1;
    string command = 2;
    int32 timeout = 3;
    bool parallel = 4;
}

message BatchCommandResponse {
    string batch_id = 1;
    map<string, CommandResponse> results = 2;
    int32 success_count = 3;
    int32 failure_count = 4;
}

message GetCommandHistoryRequest {
    string device_id = 1;
    string user_id = 2;
    google.protobuf.Timestamp start_time = 3;
    google.protobuf.Timestamp end_time = 4;
    string status = 5;
    int32 page = 6;
    int32 limit = 7;
}

message CommandHistoryResponse {
    repeated CommandResponse commands = 1;
    int32 total = 2;
    int32 page = 3;
    int32 limit = 4;
}

message CancelCommandRequest {
    string command_id = 1;
}

message CancelCommandResponse {
    bool success = 1;
    string message = 2;
}

// Command Templates
message CommandTemplate {
    string id = 1;
    string name = 2;
    string description = 3;
    string command_template = 4;
    repeated string parameters = 5;
    string device_type = 6;
    string category = 7;
    bool is_system = 8;
    string created_by = 9;
    google.protobuf.Timestamp created_at = 10;
}

message CreateCommandTemplateRequest {
    CommandTemplate template = 1;
}

message GetCommandTemplateRequest {
    string template_id = 1;
}

message ListCommandTemplatesRequest {
    string device_type = 1;
    string category = 2;
    int32 page = 3;
    int32 limit = 4;
}

message ListCommandTemplatesResponse {
    repeated CommandTemplate templates = 1;
    int32 total = 2;
    int32 page = 3;
    int32 limit = 4;
}

message CommandTemplateResponse {
    CommandTemplate template = 1;
}

// Command Scheduling
message ScheduleCommandRequest {
    string device_id = 1;
    string command = 2;
    google.protobuf.Timestamp execute_at = 3;
    bool repeat = 4;
    string repeat_interval = 5;
}

message ScheduleCommandResponse {
    string schedule_id = 1;
    string device_id = 2;
    string command = 3;
    google.protobuf.Timestamp execute_at = 4;
    string status = 5;
}

message GetScheduledCommandsRequest {
    string device_id = 1;
    string status = 2;
    int32 page = 3;
    int32 limit = 4;
}

message ScheduledCommandsResponse {
    repeated ScheduleCommandResponse schedules = 1;
    int32 total = 2;
    int32 page = 3;
    int32 limit = 4;
}
```

### 3. Upgrade Service

#### Upgrade.proto
```protobuf
syntax = "proto3";

package api.upgrade.v1;

import "google/protobuf/timestamp.proto";
import "google/protobuf/empty.proto";

option go_package = "device-maintenance-server/api/proto;api";

service UpgradeService {
    // Firmware Management
    rpc UploadFirmware(UploadFirmwareRequest) returns (UploadFirmwareResponse);
    rpc ValidateFirmware(ValidateFirmwareRequest) returns (ValidateFirmwareResponse);
    rpc ListFirmware(ListFirmwareRequest) returns (ListFirmwareResponse);
    rpc DeleteFirmware(DeleteFirmwareRequest) returns (google.protobuf.Empty);

    // Upgrade Operations
    rpc StartUpgrade(StartUpgradeRequest) returns (UpgradeJobResponse);
    rpc GetUpgradeStatus(GetUpgradeStatusRequest) returns (UpgradeJobResponse);
    rpc ListUpgradeJobs(ListUpgradeJobsRequest) returns (ListUpgradeJobsResponse);
    rpc CancelUpgrade(CancelUpgradeRequest) returns (CancelUpgradeResponse);
    rpc RollbackUpgrade(RollbackUpgradeRequest) returns (RollbackUpgradeResponse);

    // Upgrade Streaming
    rpc StreamUpgradeProgress(StreamUpgradeProgressRequest) returns (stream UpgradeProgress);
}

message Firmware {
    string id = 1;
    string filename = 2;
    string version = 3;
    string device_type = 4;
    string model = 5;
    int64 size = 6;
    string checksum = 7;
    string description = 8;
    string status = 9;
    string created_by = 10;
    google.protobuf.Timestamp created_at = 11;
}

message UploadFirmwareRequest {
    string filename = 1;
    bytes file_data = 2;
    string version = 3;
    string device_type = 4;
    string model = 5;
    string description = 6;
}

message UploadFirmwareResponse {
    Firmware firmware = 1;
    string upload_url = 2;
}

message ValidateFirmwareRequest {
    string firmware_id = 1;
}

message ValidateFirmwareResponse {
    bool valid = 1;
    string message = 2;
    repeated string warnings = 3;
    repeated string errors = 4;
}

message ListFirmwareRequest {
    string device_type = 1;
    string model = 2;
    int32 page = 3;
    int32 limit = 4;
}

message ListFirmwareResponse {
    repeated Firmware firmware_list = 1;
    int32 total = 2;
    int32 page = 3;
    int32 limit = 4;
}

message DeleteFirmwareRequest {
    string firmware_id = 1;
}

// Upgrade Jobs
message UpgradeJob {
    string id = 1;
    string device_id = 2;
    string firmware_id = 3;
    string firmware_version = 4;
    string status = 5;
    int32 progress = 6;
    string progress_message = 7;
    string error_message = 8;
    string backup_path = 9;
    bool rollback_available = 10;
    google.protobuf.Timestamp started_at = 11;
    google.protobuf.Timestamp completed_at = 12;
    google.protobuf.Timestamp created_at = 13;
}

message StartUpgradeRequest {
    string device_id = 1;
    string firmware_id = 2;
    bool create_backup = 3;
}

message UpgradeJobResponse {
    UpgradeJob job = 1;
}

message GetUpgradeStatusRequest {
    string job_id = 1;
}

message ListUpgradeJobsRequest {
    string device_id = 1;
    string status = 2;
    int32 page = 3;
    int32 limit = 4;
}

message ListUpgradeJobsResponse {
    repeated UpgradeJob jobs = 1;
    int32 total = 2;
    int32 page = 3;
    int32 limit = 4;
}

message CancelUpgradeRequest {
    string job_id = 1;
}

message CancelUpgradeResponse {
    bool success = 1;
    string message = 2;
}

message RollbackUpgradeRequest {
    string job_id = 1;
}

message RollbackUpgradeResponse {
    bool success = 1;
    string message = 2;
    string rollback_job_id = 3;
}

message StreamUpgradeProgressRequest {
    string job_id = 1;
}

message UpgradeProgress {
    string job_id = 1;
    string device_id = 2;
    string stage = 3;
    int32 progress = 4;
    string message = 5;
    google.protobuf.Timestamp timestamp = 6;
}
```

### 4. Auth Service

#### Auth.proto
```protobuf
syntax = "proto3";

package api.auth.v1;

import "google/protobuf/timestamp.proto";

option go_package = "device-maintenance-server/api/proto;api";

service AuthService {
    // Authentication
    rpc Login(LoginRequest) returns (LoginResponse);
    rpc Logout(LogoutRequest) returns (LogoutResponse);
    rpc RefreshToken(RefreshTokenRequest) returns (RefreshTokenResponse);
    rpc ValidateToken(ValidateTokenRequest) returns (ValidateTokenResponse);

    // User Management
    rpc CreateUser(CreateUserRequest) returns (UserResponse);
    rpc GetUser(GetUserRequest) returns (UserResponse);
    rpc ListUsers(ListUsersRequest) returns (ListUsersResponse);
    rpc UpdateUser(UpdateUserRequest) returns (UserResponse);
    rpc DeleteUser(DeleteUserRequest) returns (DeleteUserResponse);

    // Authorization
    rpc CheckPermission(CheckPermissionRequest) returns (CheckPermissionResponse);
    rpc GetUserPermissions(GetUserPermissionsRequest) returns (UserPermissionsResponse);
}

message User {
    string id = 1;
    string username = 2;
    string email = 3;
    string full_name = 4;
    string role = 5;
    bool is_active = 6;
    google.protobuf.Timestamp last_login = 7;
    google.protobuf.Timestamp created_at = 8;
}

message LoginRequest {
    string username = 1;
    string password = 2;
    string device_info = 3;
}

message LoginResponse {
    User user = 1;
    string access_token = 2;
    string refresh_token = 3;
    google.protobuf.Timestamp expires_at = 4;
    repeated string permissions = 5;
}

message LogoutRequest {
    string refresh_token = 1;
}

message LogoutResponse {
    bool success = 1;
    string message = 2;
}

message RefreshTokenRequest {
    string refresh_token = 1;
}

message RefreshTokenResponse {
    string access_token = 2;
    string refresh_token = 3;
    google.protobuf.Timestamp expires_at = 4;
}

message ValidateTokenRequest {
    string access_token = 1;
}

message ValidateTokenResponse {
    bool valid = 1;
    User user = 2;
    repeated string permissions = 3;
}

message CreateUserRequest {
    string username = 1;
    string email = 2;
    string password = 3;
    string full_name = 4;
    string role = 5;
}

message GetUserRequest {
    string user_id = 1;
}

message ListUsersRequest {
    int32 page = 1;
    int32 limit = 2;
    string role = 3;
    bool is_active = 4;
}

message ListUsersResponse {
    repeated User users = 1;
    int32 total = 2;
    int32 page = 3;
    int32 limit = 4;
}

message UpdateUserRequest {
    string user_id = 1;
    string full_name = 2;
    string email = 3;
    string role = 4;
    bool is_active = 5;
}

message DeleteUserRequest {
    string user_id = 1;
}

message DeleteUserResponse {
    bool success = 1;
    string message = 2;
}

message UserResponse {
    User user = 1;
}

message CheckPermissionRequest {
    string user_id = 1;
    string permission = 2;
    string resource = 3;
}

message CheckPermissionResponse {
    bool granted = 1;
    string reason = 2;
}

message GetUserPermissionsRequest {
    string user_id = 1;
}

message UserPermissionsResponse {
    repeated string permissions = 1;
    map<string, repeated string> resource_permissions = 2;
}
```

---

## 🌐 REST API Specification

### 1. Device API

#### OpenAPI Specification (device-api.yaml)
```yaml
openapi: 3.0.0
info:
  title: Device Maintenance API - Device Management
  version: 1.0.0
  description: REST API for device management operations

servers:
  - url: https://api.device-maintenance.com/v1
    description: Production server
  - url: https://staging-api.device-maintenance.com/v1
    description: Staging server

paths:
  /devices:
    get:
      summary: List devices
      tags:
        - Device Management
      security:
        - BearerAuth: []
      parameters:
        - name: page
          in: query
          schema:
            type: integer
            default: 1
        - name: limit
          in: query
          schema:
            type: integer
            default: 20
        - name: device_type
          in: query
          schema:
            type: string
        - name: status
          in: query
          schema:
            type: string
            enum: [online, offline, connecting, error]
        - name: search
          in: query
          schema:
            type: string
      responses:
        '200':
          description: Device list
          content:
            application/json:
              schema:
                type: object
                properties:
                  devices:
                    type: array
                    items:
                      $ref: '#/components/schemas/Device'
                  total:
                    type: integer
                  page:
                    type: integer
                  limit:
                    type: integer

    post:
      summary: Create device
      tags:
        - Device Management
      security:
        - BearerAuth: []
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/CreateDeviceRequest'
      responses:
        '201':
          description: Device created
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Device'

  /devices/{deviceId}:
    get:
      summary: Get device details
      tags:
        - Device Management
      security:
        - BearerAuth: []
      parameters:
        - name: deviceId
          in: path
          required: true
          schema:
            type: string
      responses:
        '200':
          description: Device details
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Device'
        '404':
          description: Device not found

    put:
      summary: Update device
      tags:
        - Device Management
      security:
        - BearerAuth: []
      parameters:
        - name: deviceId
          in: path
          required: true
          schema:
            type: string
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/UpdateDeviceRequest'
      responses:
        '200':
          description: Device updated
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Device'

    delete:
      summary: Delete device
      tags:
        - Device Management
      security:
        - BearerAuth: []
      parameters:
        - name: deviceId
          in: path
          required: true
          schema:
            type: string
      responses:
        '204':
          description: Device deleted
        '404':
          description: Device not found

  /devices/{deviceId}/connect:
    post:
      summary: Connect to device
      tags:
        - Device Connection
      security:
        - BearerAuth: []
      parameters:
        - name: deviceId
          in: path
          required: true
          schema:
            type: string
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/ConnectDeviceRequest'
      responses:
        '200':
          description: Connection established
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ConnectionResponse'

  /devices/{deviceId}/disconnect:
    post:
      summary: Disconnect from device
      tags:
        - Device Connection
      security:
        - BearerAuth: []
      parameters:
        - name: deviceId
          in: path
          required: true
          schema:
            type: string
      responses:
        '200':
          description: Device disconnected
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/DisconnectResponse'

  /devices/{deviceId}/status:
    get:
      summary: Get device status
      tags:
        - Device Status
      security:
        - BearerAuth: []
      parameters:
        - name: deviceId
          in: path
          required: true
          schema:
            type: string
      responses:
        '200':
          description: Device status
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/DeviceStatusResponse'

components:
  securitySchemes:
    BearerAuth:
      type: http
      scheme: bearer
      bearerFormat: JWT

  schemas:
    Device:
      type: object
      properties:
        id:
          type: string
          format: uuid
        name:
          type: string
        ip_address:
          type: string
          format: ipv4
        mac_address:
          type: string
          format: mac
        device_type:
          type: string
        model:
          type: string
        serial_number:
          type: string
        firmware_version:
          type: string
        location:
          type: string
        description:
          type: string
        connection_type:
          type: string
          enum: [ssh, telnet]
        connection_port:
          type: integer
        status:
          type: string
          enum: [online, offline, connecting, error]
        last_seen:
          type: string
          format: date-time
        created_by:
          type: string
        created_at:
          type: string
          format: date-time
        updated_at:
          type: string
          format: date-time

    CreateDeviceRequest:
      type: object
      properties:
        name:
          type: string
        ip_address:
          type: string
        device_type:
          type: string
        model:
          type: string
        connection_config:
          $ref: '#/components/schemas/ConnectionConfig'

    ConnectionConfig:
      type: object
      properties:
        username:
          type: string
        password:
          type: string
        use_password_file:
          type: boolean
        password_file_path:
          type: string
        timeout:
          type: integer
        retry_count:
          type: integer

    ConnectionResponse:
      type: object
      properties:
        connection_id:
          type: string
        device_id:
          type: string
        status:
          type: string
        message:
          type: string

    DeviceStatusResponse:
      type: object
      properties:
        device_id:
          type: string
        status:
          type: string
        metrics:
          $ref: '#/components/schemas/DeviceMetrics'
        timestamp:
          type: string
          format: date-time

    DeviceMetrics:
      type: object
      properties:
        cpu_usage:
          type: number
        memory_usage:
          type: number
        disk_usage:
          type: number
        uptime:
          type: integer
        temperature:
          type: number
        custom_metrics:
          type: object
          additionalProperties:
            type: string
```

### 2. Command API

#### OpenAPI Specification (command-api.yaml)
```yaml
openapi: 3.0.0
info:
  title: Device Maintenance API - Command Execution
  version: 1.0.0
  description: REST API for command execution and management

paths:
  /devices/{deviceId}/commands:
    post:
      summary: Execute command on device
      tags:
        - Command Execution
      security:
        - BearerAuth: []
      parameters:
        - name: deviceId
          in: path
          required: true
          schema:
            type: string
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/ExecuteCommandRequest'
      responses:
        '200':
          description: Command execution started
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/CommandResponse'

  /devices/{deviceId}/commands/batch:
    post:
      summary: Execute batch commands
      tags:
        - Command Execution
      security:
        - BearerAuth: []
      parameters:
        - name: deviceId
          in: path
          required: true
          schema:
            type: string
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/BatchCommandRequest'
      responses:
        '200':
          description: Batch command execution started
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/BatchCommandResponse'

  /devices/{deviceId}/commands/history:
    get:
      summary: Get command history
      tags:
        - Command History
      security:
        - BearerAuth: []
      parameters:
        - name: deviceId
          in: path
          required: true
          schema:
            type: string
        - name: page
          in: query
          schema:
            type: integer
        - name: limit
          in: query
          schema:
            type: integer
        - name: status
          in: query
          schema:
            type: string
      responses:
        '200':
          description: Command history
          content:
            application/json:
              schema:
                type: object
                properties:
                  commands:
                    type: array
                    items:
                      $ref: '#/components/schemas/CommandResponse'
                  total:
                    type: integer
                  page:
                    type: integer
                  limit:
                    type: integer

  /commands/templates:
    get:
      summary: List command templates
      tags:
        - Command Templates
      security:
        - BearerAuth: []
      parameters:
        - name: device_type
          in: query
          schema:
            type: string
        - name: category
          in: query
          schema:
            type: string
      responses:
        '200':
          description: Command templates
          content:
            application/json:
              schema:
                type: object
                properties:
                  templates:
                    type: array
                    items:
                      $ref: '#/components/schemas/CommandTemplate'
                  total:
                    type: integer

components:
  schemas:
    ExecuteCommandRequest:
      type: object
      properties:
        command:
          type: string
        timeout:
          type: integer
          default: 30
        working_directory:
          type: string
        environment:
          type: object
          additionalProperties:
            type: string

    CommandResponse:
      type: object
      properties:
        command_id:
          type: string
        device_id:
          type: string
        command:
          type: string
        output:
          type: string
        exit_code:
          type: integer
        status:
          type: string
          enum: [pending, running, completed, failed, timeout]
        error:
          type: string
        execution_time:
          type: integer
        timestamp:
          type: string
          format: date-time

    BatchCommandRequest:
      type: object
      properties:
        commands:
          type: array
          items:
            type: string
        parallel:
          type: boolean
          default: false
        timeout:
          type: integer
          default: 30

    BatchCommandResponse:
      type: object
      properties:
        batch_id:
          type: string
        results:
          type: object
          additionalProperties:
            $ref: '#/components/schemas/CommandResponse'
        success_count:
          type: integer
        failure_count:
          type: integer

    CommandTemplate:
      type: object
      properties:
        id:
          type: string
        name:
          type: string
        description:
          type: string
        command_template:
          type: string
        parameters:
          type: array
          items:
            type: string
        device_type:
          type: string
        category:
          type: string
        is_system:
          type: boolean
        created_by:
          type: string
        created_at:
          type: string
          format: date-time
```

---

## 📡 WebSocket Protocol

### WebSocket Message Types

#### Base Message Structure
```typescript
interface BaseWSMessage {
  id: string;
  type: WSMessageType;
  timestamp: number;
  payload: any;
}

enum WSMessageType {
  // Connection
  CONNECT = 'connect',
  DISCONNECT = 'disconnect',
  HEARTBEAT = 'heartbeat',

  // Device events
  DEVICE_CONNECTED = 'device_connected',
  DEVICE_DISCONNECTED = 'device_disconnected',
  DEVICE_STATUS_UPDATE = 'device_status_update',

  // Command events
  COMMAND_STARTED = 'command_started',
  COMMAND_OUTPUT = 'command_output',
  COMMAND_COMPLETED = 'command_completed',
  COMMAND_FAILED = 'command_failed',

  // Upgrade events
  UPGRADE_STARTED = 'upgrade_started',
  UPGRADE_PROGRESS = 'upgrade_progress',
  UPGRADE_COMPLETED = 'upgrade_completed',
  UPGRADE_FAILED = 'upgrade_failed',

  // Diagnostic events
  DIAGNOSTIC_STARTED = 'diagnostic_started',
  DIAGNOSTIC_PROGRESS = 'diagnostic_progress',
  DIAGNOSTIC_COMPLETED = 'diagnostic_completed',

  // System events
  SYSTEM_NOTIFICATION = 'system_notification',
  USER_JOINED = 'user_joined',
  USER_LEFT = 'user_left'
}
```

#### Device Event Messages
```typescript
interface DeviceConnectedMessage {
  type: WSMessageType.DEVICE_CONNECTED;
  payload: {
    deviceId: string;
    deviceName: string;
    connectionType: 'ssh' | 'telnet';
    timestamp: number;
  };
}

interface DeviceStatusUpdateMessage {
  type: WSMessageType.DEVICE_STATUS_UPDATE;
  payload: {
    deviceId: string;
    status: 'online' | 'offline' | 'connecting' | 'error';
    metrics: DeviceMetrics;
    timestamp: number;
  };
}
```

#### Command Event Messages
```typescript
interface CommandStartedMessage {
  type: WSMessageType.COMMAND_STARTED;
  payload: {
    commandId: string;
    deviceId: string;
    command: string;
    userId: string;
    timestamp: number;
  };
}

interface CommandOutputMessage {
  type: WSMessageType.COMMAND_OUTPUT;
  payload: {
    commandId: string;
    deviceId: string;
    output: string;
    timestamp: number;
  };
}

interface CommandCompletedMessage {
  type: WSMessageType.COMMAND_COMPLETED;
  payload: {
    commandId: string;
    deviceId: string;
    exitCode: number;
    executionTime: number;
    timestamp: number;
  };
}
```

#### Upgrade Event Messages
```typescript
interface UpgradeStartedMessage {
  type: WSMessageType.UPGRADE_STARTED;
  payload: {
    jobId: string;
    deviceId: string;
    firmwareVersion: string;
    userId: string;
    timestamp: number;
  };
}

interface UpgradeProgressMessage {
  type: WSMessageType.UPGRADE_PROGRESS;
  payload: {
    jobId: string;
    deviceId: string;
    stage: 'downloading' | 'installing' | 'validating' | 'rebooting';
    progress: number;
    message: string;
    timestamp: number;
  };
}
```

### WebSocket Client Implementation

#### Client-Side WebSocket Manager
```typescript
class WebSocketManager {
  private ws: WebSocket | null = null;
  private reconnectAttempts = 0;
  private maxReconnectAttempts = 5;
  private reconnectInterval = 5000;
  private subscriptions: Map<string, Function[]> = new Map();

  constructor(private url: string) {}

  connect() {
    this.ws = new WebSocket(this.url);

    this.ws.onopen = () => {
      console.log('WebSocket connected');
      this.reconnectAttempts = 0;
      this.heartbeat();
    };

    this.ws.onmessage = (event) => {
      const message = JSON.parse(event.data);
      this.handleMessage(message);
    };

    this.ws.onclose = () => {
      console.log('WebSocket disconnected');
      this.reconnect();
    };

    this.ws.onerror = (error) => {
      console.error('WebSocket error:', error);
    };
  }

  subscribe(eventType: string, callback: Function) {
    if (!this.subscriptions.has(eventType)) {
      this.subscriptions.set(eventType, []);
    }
    this.subscriptions.get(eventType)!.push(callback);
  }

  unsubscribe(eventType: string, callback: Function) {
    const callbacks = this.subscriptions.get(eventType);
    if (callbacks) {
      const index = callbacks.indexOf(callback);
      if (index > -1) {
        callbacks.splice(index, 1);
      }
    }
  }

  private handleMessage(message: BaseWSMessage) {
    const callbacks = this.subscriptions.get(message.type);
    if (callbacks) {
      callbacks.forEach(callback => callback(message.payload));
    }
  }

  private reconnect() {
    if (this.reconnectAttempts < this.maxReconnectAttempts) {
      this.reconnectAttempts++;
      setTimeout(() => {
        console.log(`Reconnecting... Attempt ${this.reconnectAttempts}`);
        this.connect();
      }, this.reconnectInterval);
    }
  }

  private heartbeat() {
    setInterval(() => {
      if (this.ws && this.ws.readyState === WebSocket.OPEN) {
        this.ws.send(JSON.stringify({
          type: WSMessageType.HEARTBEAT,
          timestamp: Date.now()
        }));
      }
    }, 30000);
  }
}
```

### WebSocket Server Implementation

#### Server-Side WebSocket Hub
```go
// internal/api/websocket/hub.go
type Hub struct {
    clients    map[*Client]bool
    broadcast  chan []byte
    register   chan *Client
    unregister chan *Client
    rooms      map[string]map[*Client]bool
}

func NewHub() *Hub {
    return &Hub{
        broadcast:  make(chan []byte),
        register:   make(chan *Client),
        unregister: make(chan *Client),
        clients:    make(map[*Client]bool),
        rooms:      make(map[string]map[*Client]bool),
    }
}

func (h *Hub) run() {
    for {
        select {
        case client := <-h.register:
            h.clients[client] = true

        case client := <-h.unregister:
            if _, ok := h.clients[client]; ok {
                delete(h.clients, client)
                close(client.send)
            }

        case message := <-h.broadcast:
            for client := range h.clients {
                select {
                case client.send <- message:
                default:
                    close(client.send)
                    delete(h.clients, client)
                }
            }
        }
    }
}

func (h *Hub) Subscribe(client *Client, room string) {
    if _, ok := h.rooms[room]; !ok {
        h.rooms[room] = make(map[*Client]bool)
    }
    h.rooms[room][client] = true
}

func (h *Hub) Unsubscribe(client *Client, room string) {
    if roomClients, ok := h.rooms[room]; ok {
        delete(roomClients, client)
        if len(roomClients) == 0 {
            delete(h.rooms, room)
        }
    }
}

func (h *Hub) BroadcastToRoom(room string, message []byte) {
    if roomClients, ok := h.rooms[room]; ok {
        for client := range roomClients {
            select {
            case client.send <- message:
            default:
                close(client.send)
                delete(roomClients, client)
                if len(roomClients) == 0 {
                    delete(h.rooms, room)
                }
            }
        }
    }
}
```

---

## 🔐 Authentication & Authorization

### JWT Token Structure
```typescript
interface JWTPayload {
  sub: string;           // User ID
  username: string;      // Username
  role: string;          // User role
  permissions: string[]; // User permissions
  iat: number;          // Issued at
  exp: number;          // Expires at
  iss: string;          // Issuer
}
```

### API Key Authentication
```typescript
interface APIKey {
  id: string;
  key: string;
  secret: string;
  name: string;
  permissions: string[];
  expires_at?: number;
  created_at: number;
}
```

### Permission Matrix
```typescript
enum Permission {
  // Device permissions
  DEVICE_READ = 'device:read',
  DEVICE_WRITE = 'device:write',
  DEVICE_DELETE = 'device:delete',
  DEVICE_CONNECT = 'device:connect',

  // Command permissions
  COMMAND_EXECUTE = 'command:execute',
  COMMAND_READ = 'command:read',
  COMMAND_DELETE = 'command:delete',

  // Upgrade permissions
  UPGRADE_EXECUTE = 'upgrade:execute',
  UPGRADE_READ = 'upgrade:read',
  UPGRADE_DELETE = 'upgrade:delete',

  // Admin permissions
  USER_MANAGE = 'user:manage',
  SYSTEM_CONFIG = 'system:config',
  AUDIT_READ = 'audit:read'
}

// Role-based permissions
const ROLE_PERMISSIONS = {
  admin: Object.values(Permission),
  operator: [
    Permission.DEVICE_READ,
    Permission.DEVICE_WRITE,
    Permission.DEVICE_CONNECT,
    Permission.COMMAND_EXECUTE,
    Permission.COMMAND_READ,
    Permission.UPGRADE_EXECUTE,
    Permission.UPGRADE_READ
  ],
  viewer: [
    Permission.DEVICE_READ,
    Permission.COMMAND_READ,
    Permission.UPGRADE_READ
  ]
};
```