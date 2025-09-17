# Database Schema Design

## 📋 Database Overview

The system uses a multi-database architecture:
- **PostgreSQL**: Primary relational database for structured data
- **Redis**: Caching and session management
- **InfluxDB**: Time-series data for metrics and monitoring
- **MinIO**: Object storage for files and firmware

---

## 🗄️ PostgreSQL Schema

### 1. Users Table
```sql
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(100) NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'user',
    is_active BOOLEAN DEFAULT true,
    last_login TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT role_check CHECK (role IN ('admin', 'operator', 'viewer'))
);

-- Indexes
CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_role ON users(role);
```

### 2. Devices Table
```sql
CREATE TABLE devices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    ip_address INET NOT NULL,
    mac_address MACADDR,
    device_type VARCHAR(50) NOT NULL,
    model VARCHAR(100),
    serial_number VARCHAR(100),
    firmware_version VARCHAR(50),
    location VARCHAR(200),
    description TEXT,
    connection_type VARCHAR(10) NOT NULL DEFAULT 'ssh',
    connection_port INTEGER DEFAULT 22,
    status VARCHAR(20) NOT NULL DEFAULT 'offline',
    last_seen TIMESTAMP,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT connection_type_check CHECK (connection_type IN ('ssh', 'telnet')),
    CONSTRAINT status_check CHECK (status IN ('online', 'offline', 'connecting', 'error'))
);

-- Indexes
CREATE INDEX idx_devices_ip ON devices(ip_address);
CREATE INDEX idx_devices_status ON devices(status);
CREATE INDEX idx_devices_type ON devices(device_type);
CREATE INDEX idx_devices_created_by ON devices(created_by);
CREATE UNIQUE INDEX idx_devices_serial ON devices(serial_number) WHERE serial_number IS NOT NULL;
```

### 3. Device Connections Table
```sql
CREATE TABLE device_connections (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    connection_id VARCHAR(100) UNIQUE NOT NULL,
    username VARCHAR(50) NOT NULL,
    password_encrypted TEXT NOT NULL,
    password_file_path TEXT,
    connection_config JSONB,
    is_active BOOLEAN DEFAULT true,
    last_connected TIMESTAMP,
    last_disconnected TIMESTAMP,
    connection_count INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_device FOREIGN KEY (device_id) REFERENCES devices(id)
);

-- Indexes
CREATE INDEX idx_connections_device_id ON device_connections(device_id);
CREATE INDEX idx_connections_active ON device_connections(is_active);
CREATE INDEX idx_connections_last_connected ON device_connections(last_connected);
```

### 4. Command History Table
```sql
CREATE TABLE command_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id),
    command TEXT NOT NULL,
    command_type VARCHAR(20) NOT NULL DEFAULT 'custom',
    output TEXT,
    exit_code INTEGER,
    execution_time INTEGER,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    error_message TEXT,
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_device FOREIGN KEY (device_id) REFERENCES devices(id),
    CONSTRAINT fk_user FOREIGN KEY (user_id) REFERENCES users(id),
    CONSTRAINT status_check CHECK (status IN ('pending', 'running', 'completed', 'failed', 'timeout'))
);

-- Indexes
CREATE INDEX idx_commands_device_id ON command_history(device_id);
CREATE INDEX idx_commands_user_id ON command_history(user_id);
CREATE INDEX idx_commands_status ON command_history(status);
CREATE INDEX idx_commands_created_at ON command_history(created_at);
CREATE INDEX idx_commands_started_at ON command_history(started_at);
```

### 5. Upgrade Jobs Table
```sql
CREATE TABLE upgrade_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id),
    firmware_version VARCHAR(50) NOT NULL,
    firmware_file_path TEXT NOT NULL,
    firmware_checksum VARCHAR(64) NOT NULL,
    file_size BIGINT,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    progress INTEGER DEFAULT 0,
    progress_message TEXT,
    error_message TEXT,
    backup_path TEXT,
    rollback_available BOOLEAN DEFAULT false,
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_device FOREIGN KEY (device_id) REFERENCES devices(id),
    CONSTRAINT fk_user FOREIGN KEY (user_id) REFERENCES users(id),
    CONSTRAINT status_check CHECK (status IN ('pending', 'validating', 'downloading', 'installing', 'completed', 'failed', 'cancelled')),
    CONSTRAINT progress_check CHECK (progress >= 0 AND progress <= 100)
);

-- Indexes
CREATE INDEX idx_upgrades_device_id ON upgrade_jobs(device_id);
CREATE INDEX idx_upgrades_user_id ON upgrade_jobs(user_id);
CREATE INDEX idx_upgrades_status ON upgrade_jobs(status);
CREATE INDEX idx_upgrades_created_at ON upgrade_jobs(created_at);
```

### 6. Network Diagnostics Table
```sql
CREATE TABLE network_diagnostics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id),
    test_type VARCHAR(20) NOT NULL,
    target_address INET,
    test_config JSONB,
    results JSONB,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    execution_time INTEGER,
    error_message TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP,

    CONSTRAINT fk_device FOREIGN KEY (device_id) REFERENCES devices(id),
    CONSTRAINT fk_user FOREIGN KEY (user_id) REFERENCES users(id),
    CONSTRAINT test_type_check CHECK (test_type IN ('ping', 'traceroute', 'port_scan', 'speed_test')),
    CONSTRAINT status_check CHECK (status IN ('pending', 'running', 'completed', 'failed'))
);

-- Indexes
CREATE INDEX idx_diagnostics_device_id ON network_diagnostics(device_id);
CREATE INDEX idx_diagnostics_user_id ON network_diagnostics(user_id);
CREATE INDEX idx_diagnostics_test_type ON network_diagnostics(test_type);
CREATE INDEX idx_diagnostics_created_at ON network_diagnostics(created_at);
```

### 7. Audit Log Table
```sql
CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id),
    action VARCHAR(100) NOT NULL,
    resource_type VARCHAR(50) NOT NULL,
    resource_id UUID,
    resource_name VARCHAR(200),
    details JSONB,
    ip_address INET,
    user_agent TEXT,
    result VARCHAR(20) NOT NULL,
    error_message TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT result_check CHECK (result IN ('success', 'failure', 'partial'))
);

-- Indexes
CREATE INDEX idx_audit_user_id ON audit_logs(user_id);
CREATE INDEX idx_audit_action ON audit_logs(action);
CREATE INDEX idx_audit_resource_type ON audit_logs(resource_type);
CREATE INDEX idx_audit_created_at ON audit_logs(created_at);
CREATE INDEX idx_audit_result ON audit_logs(result);
```

### 8. System Configuration Table
```sql
CREATE TABLE system_config (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    config_key VARCHAR(100) UNIQUE NOT NULL,
    config_value TEXT NOT NULL,
    config_type VARCHAR(20) NOT NULL DEFAULT 'string',
    description TEXT,
    is_sensitive BOOLEAN DEFAULT false,
    is_active BOOLEAN DEFAULT true,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT config_type_check CHECK (config_type IN ('string', 'integer', 'boolean', 'json', 'encrypted'))
);

-- Indexes
CREATE INDEX idx_config_key ON system_config(config_key);
CREATE INDEX idx_config_type ON system_config(config_type);
CREATE INDEX idx_config_active ON system_config(is_active);
```

### 9. User Sessions Table
```sql
CREATE TABLE user_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    session_token VARCHAR(255) UNIQUE NOT NULL,
    refresh_token VARCHAR(255) UNIQUE NOT NULL,
    ip_address INET,
    user_agent TEXT,
    expires_at TIMESTAMP NOT NULL,
    last_active TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    is_revoked BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_user FOREIGN KEY (user_id) REFERENCES users(id)
);

-- Indexes
CREATE INDEX idx_sessions_user_id ON user_sessions(user_id);
CREATE INDEX idx_sessions_token ON user_sessions(session_token);
CREATE INDEX idx_sessions_expires_at ON user_sessions(expires_at);
CREATE INDEX idx_sessions_revoked ON user_sessions(is_revoked);
```

### 10. Device Metrics Table (for InfluxDB)
```sql
-- This table will be created in InfluxDB for time-series data
-- InfluxDB measurement: device_metrics
-- Tags: device_id, device_type, metric_type
-- Fields: value, unit, status
-- Timestamp: automatic

-- Example InfluxDB line protocol:
-- device_metrics,device_id=device-123,device_type=router,metric_type=cpu_usage value=85.5,unit="%",status="normal" 1634567890
```

---

## 🔄 Database Relationships

### Entity Relationship Diagram
```
Users (1) ←→ (N) Devices
Users (1) ←→ (N) Command_History
Users (1) ←→ (N) Upgrade_Jobs
Users (1) ←→ (N) Network_Diagnostics
Users (1) ←→ (N) User_Sessions
Users (1) ←→ (N) Audit_Logs
Users (1) ←→ (N) System_Config

Devices (1) ←→ (N) Device_Connections
Devices (1) ←→ (N) Command_History
Devices (1) ←→ (N) Upgrade_Jobs
Devices (1) ←→ (N) Network_Diagnostics
```

### Foreign Key Constraints
```sql
-- Device cascade deletion
ALTER TABLE device_connections
DROP CONSTRAINT fk_device,
ADD CONSTRAINT fk_device
FOREIGN KEY (device_id) REFERENCES devices(id) ON DELETE CASCADE;

ALTER TABLE command_history
DROP CONSTRAINT fk_device,
ADD CONSTRAINT fk_device
FOREIGN KEY (device_id) REFERENCES devices(id) ON DELETE CASCADE;

ALTER TABLE upgrade_jobs
DROP CONSTRAINT fk_device,
ADD CONSTRAINT fk_device
FOREIGN KEY (device_id) REFERENCES devices(id) ON DELETE CASCADE;

ALTER TABLE network_diagnostics
DROP CONSTRAINT fk_device,
ADD CONSTRAINT fk_device
FOREIGN KEY (device_id) REFERENCES devices(id) ON DELETE CASCADE;
```

---

## 📊 Database Views

### 1. Device Status View
```sql
CREATE VIEW device_status_view AS
SELECT
    d.id,
    d.name,
    d.ip_address,
    d.device_type,
    d.status,
    d.last_seen,
    u.username as created_by,
    COUNT(DISTINCT ch.id) as total_commands,
    COUNT(DISTINCT CASE WHEN ch.status = 'completed' THEN ch.id END) as successful_commands,
    COUNT(DISTINCT CASE WHEN ch.status = 'failed' THEN ch.id END) as failed_commands,
    MAX(ch.created_at) as last_command_time
FROM devices d
LEFT JOIN users u ON d.created_by = u.id
LEFT JOIN command_history ch ON d.id = ch.device_id
GROUP BY d.id, d.name, d.ip_address, d.device_type, d.status, d.last_seen, u.username;
```

### 2. User Activity View
```sql
CREATE VIEW user_activity_view AS
SELECT
    u.id,
    u.username,
    u.full_name,
    u.role,
    u.is_active,
    u.last_login,
    COUNT(DISTINCT al.id) as total_actions,
    COUNT(DISTINCT CASE WHEN al.result = 'success' THEN al.id END) as successful_actions,
    COUNT(DISTINCT CASE WHEN al.result = 'failure' THEN al.id END) as failed_actions,
    MAX(al.created_at) as last_action_time
FROM users u
LEFT JOIN audit_logs al ON u.id = al.user_id
GROUP BY u.id, u.username, u.full_name, u.role, u.is_active, u.last_login;
```

### 3. System Statistics View
```sql
CREATE VIEW system_stats_view AS
SELECT
    (SELECT COUNT(*) FROM devices WHERE status = 'online') as online_devices,
    (SELECT COUNT(*) FROM devices WHERE status = 'offline') as offline_devices,
    (SELECT COUNT(*) FROM devices) as total_devices,
    (SELECT COUNT(*) FROM users WHERE is_active = true) as active_users,
    (SELECT COUNT(*) FROM command_history WHERE status = 'running') as running_commands,
    (SELECT COUNT(*) FROM upgrade_jobs WHERE status IN ('installing', 'downloading')) as active_upgrades,
    (SELECT COUNT(*) FROM user_sessions WHERE is_revoked = false AND expires_at > NOW()) as active_sessions;
```

---

## 🗂️ Redis Schema

### 1. Session Storage
```
Key Pattern: session:{session_id}
Value: JSON with user info, permissions, device access
TTL: 24 hours
```

### 2. Device Connection Pool
```
Key Pattern: connection:{device_id}
Value: JSON with connection details and status
TTL: 1 hour (auto-refresh on activity)
```

### 3. Command Queue
```
Key Pattern: queue:commands:{device_id}
Value: List of queued commands
TTL: 1 hour
```

### 4. Cache Patterns
```
Key Pattern: cache:{entity}:{id}
Value: JSON serialized entity data
TTL: 5 minutes (configurable)

Key Pattern: cache:device_status:{device_id}
Value: Current device status
TTL: 30 seconds
```

### 5. Rate Limiting
```
Key Pattern: rate_limit:{user_id}:{endpoint}
Value: Request count within time window
TTL: 1 minute
```

### 6. WebSocket Connections
```
Key Pattern: ws:user:{user_id}
Value: Set of active WebSocket connection IDs
TTL: 24 hours
```

---

## ⚡ Performance Optimizations

### 1. Indexes
- Primary keys on all tables
- Foreign key indexes
- Frequently queried column indexes
- Composite indexes for common query patterns

### 2. Partitioning
```sql
-- Partition command_history by month
CREATE TABLE command_history (
    -- Same columns as above
) PARTITION BY RANGE (created_at);

-- Create monthly partitions
CREATE TABLE command_history_2024_01 PARTITION OF command_history
FOR VALUES FROM ('2024-01-01') TO ('2024-02-01');
```

### 3. Connection Pooling
- PostgreSQL connection pool: 20-50 connections
- Redis connection pool: 10-20 connections
- InfluxDB connection pool: 5-10 connections

### 4. Query Optimization
- Use prepared statements for frequently executed queries
- Implement query result caching
- Optimize JOIN operations with proper indexes
- Use materialized views for complex aggregations

---

## 🔧 Database Migration Scripts

### Initial Migration
```sql
-- File: migrations/001_initial_schema.sql
-- Contains all the table creation statements above
-- Includes indexes, constraints, and initial data
```

### Sample Data
```sql
-- Insert default admin user
INSERT INTO users (username, email, password_hash, full_name, role)
VALUES (
    'admin',
    'admin@device-maintenance.com',
    '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2uheWG/igi.',
    'System Administrator',
    'admin'
);

-- Insert system configuration
INSERT INTO system_config (config_key, config_value, config_type, description)
VALUES
    ('max_connections_per_device', '5', 'integer', 'Maximum concurrent connections per device'),
    ('command_timeout', '300', 'integer', 'Default command timeout in seconds'),
    ('upgrade_timeout', '1800', 'integer', 'Default upgrade timeout in seconds'),
    ('log_retention_days', '90', 'integer', 'Retention period for logs in days');
```