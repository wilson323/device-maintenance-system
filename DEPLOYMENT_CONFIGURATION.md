# Deployment Configuration

## 🚀 Deployment Overview

This comprehensive deployment configuration supports multiple environments:
- **Development**: Local development setup
- **Staging**: Pre-production testing environment
- **Production**: High-availability production deployment

---

## 🐳 Docker Configuration

### 1. Base Dockerfile

#### API Service Dockerfile
```dockerfile
# deployments/docker/Dockerfile.api
FROM golang:1.21-alpine AS builder

# Install required packages
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/api/main.go

# Final stage
FROM alpine:3.19

# Install ca-certificates for HTTPS
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/main .
COPY --from=builder /app/configs ./configs

# Create non-root user
RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser

# Set permissions
RUN chown -R appuser:appuser /root
USER appuser

# Expose port
EXPOSE 8080 9090

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run the application
CMD ["./main"]
```

#### Device Service Dockerfile
```dockerfile
# deployments/docker/Dockerfile.device
FROM golang:1.21-alpine AS builder

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o device-service ./cmd/device-service/main.go

FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata openssh-client telnet

WORKDIR /root/

COPY --from=builder /app/device-service .
COPY --from=builder /app/configs ./configs

RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser

RUN chown -R appuser:appuser /root
USER appuser

EXPOSE 8081

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8081/health || exit 1

CMD ["./device-service"]
```

### 2. Docker Compose Configuration

#### Development Environment
```yaml
# deployments/docker/docker-compose.dev.yml
version: '3.8'

services:
  # API Gateway
  api:
    build:
      context: ../..
      dockerfile: deployments/docker/Dockerfile.api
    ports:
      - "8080:8080"
      - "9090:9090"
    environment:
      - GO_ENV=development
      - DB_HOST=postgres
      - DB_PORT=5432
      - DB_USER=admin
      - DB_PASSWORD=secret
      - DB_NAME=device_maintenance
      - REDIS_HOST=redis
      - REDIS_PORT=6379
      - JWT_SECRET=dev-jwt-secret-key
      - ENCRYPTION_KEY=dev-encryption-key-32-chars
    depends_on:
      - postgres
      - redis
    volumes:
      - ../..:/app
      - go-mod:/go/pkg/mod
    networks:
      - dev-network

  # Device Service
  device-service:
    build:
      context: ../..
      dockerfile: deployments/docker/Dockerfile.device
    ports:
      - "8081:8081"
    environment:
      - GO_ENV=development
      - DB_HOST=postgres
      - DB_PORT=5432
      - DB_USER=admin
      - DB_PASSWORD=secret
      - DB_NAME=device_maintenance
      - REDIS_HOST=redis
      - REDIS_PORT=6379
    depends_on:
      - postgres
      - redis
    volumes:
      - ../..:/app
      - go-mod:/go/pkg/mod
    networks:
      - dev-network

  # PostgreSQL Database
  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_DB: device_maintenance
      POSTGRES_USER: admin
      POSTGRES_PASSWORD: secret
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./init.sql:/docker-entrypoint-initdb.d/init.sql
    ports:
      - "5432:5432"
    networks:
      - dev-network

  # Redis Cache
  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data
    command: redis-server --appendonly yes
    networks:
      - dev-network

  # InfluxDB for Metrics
  influxdb:
    image: influxdb:2.7-alpine
    environment:
      DOCKER_INFLUXDB_INIT_MODE: setup
      DOCKER_INFLUXDB_INIT_USERNAME: admin
      DOCKER_INFLUXDB_INIT_PASSWORD: password
      DOCKER_INFLUXDB_INIT_ORG: device-maintenance
      DOCKER_INFLUXDB_INIT_BUCKET: metrics
      DOCKER_INFLUXDB_INIT_ADMIN_TOKEN: influxdb-token
    ports:
      - "8086:8086"
    volumes:
      - influxdb_data:/var/lib/influxdb2
    networks:
      - dev-network

  # MinIO Object Storage
  minio:
    image: minio/minio:RELEASE.2024-01-01T00-00-00Z
    environment:
      MINIO_ROOT_USER: admin
      MINIO_ROOT_PASSWORD: minio123
    ports:
      - "9000:9000"
      - "9001:9001"
    volumes:
      - minio_data:/data
    command: server /data --console-address ":9001"
    networks:
      - dev-network

  # Nginx Reverse Proxy
  nginx:
    image: nginx:alpine
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./nginx.dev.conf:/etc/nginx/nginx.conf
      - ./ssl:/etc/nginx/ssl
    depends_on:
      - api
      - device-service
    networks:
      - dev-network

volumes:
  postgres_data:
  redis_data:
  influxdb_data:
  minio_data:
  go-mod:

networks:
  dev-network:
    driver: bridge
```

#### Production Environment
```yaml
# deployments/docker/docker-compose.prod.yml
version: '3.8'

services:
  # API Gateway with multiple replicas
  api:
    image: device-maintenance/api:latest
    deploy:
      replicas: 3
      update_config:
        parallelism: 1
        delay: 10s
      restart_policy:
        condition: on-failure
    environment:
      - GO_ENV=production
      - DB_HOST=postgres-primary
      - DB_PORT=5432
      - DB_USER=${DB_USER}
      - DB_PASSWORD=${DB_PASSWORD}
      - DB_NAME=device_maintenance
      - REDIS_HOST=redis-cluster
      - REDIS_PORT=6379
      - JWT_SECRET=${JWT_SECRET}
      - ENCRYPTION_KEY=${ENCRYPTION_KEY}
      - INFLUXDB_HOST=influxdb
      - INFLUXDB_TOKEN=${INFLUXDB_TOKEN}
    depends_on:
      - postgres-primary
      - redis-cluster
    networks:
      - prod-network
    healthcheck:
      test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:8080/health"]
      interval: 30s
      timeout: 10s
      retries: 3

  # Device Service
  device-service:
    image: device-maintenance/device-service:latest
    deploy:
      replicas: 2
      update_config:
        parallelism: 1
        delay: 10s
      restart_policy:
        condition: on-failure
    environment:
      - GO_ENV=production
      - DB_HOST=postgres-primary
      - DB_USER=${DB_USER}
      - DB_PASSWORD=${DB_PASSWORD}
      - DB_NAME=device_maintenance
      - REDIS_HOST=redis-cluster
      - REDIS_PORT=6379
    depends_on:
      - postgres-primary
      - redis-cluster
    networks:
      - prod-network

  # PostgreSQL Primary-Replica Setup
  postgres-primary:
    image: postgres:15-alpine
    environment:
      POSTGRES_DB: device_maintenance
      POSTGRES_USER: ${DB_USER}
      POSTGRES_PASSWORD: ${DB_PASSWORD}
      POSTGRES_REPLICATION_MODE: master
      POSTGRES_REPLICATION_USER: replicator
      POSTGRES_REPLICATION_PASSWORD: ${REPLICATION_PASSWORD}
    volumes:
      - postgres_primary_data:/var/lib/postgresql/data
      - ./backups:/backups
    networks:
      - prod-network
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U ${DB_USER} -d device_maintenance"]
      interval: 30s
      timeout: 10s
      retries: 5

  postgres-replica:
    image: postgres:15-alpine
    environment:
      POSTGRES_REPLICATION_MODE: replica
      POSTGRES_PRIMARY_HOST: postgres-primary
      POSTGRES_PRIMARY_PORT: 5432
      POSTGRES_USER: ${DB_USER}
      POSTGRES_PASSWORD: ${DB_PASSWORD}
      POSTGRES_REPLICATION_USER: replicator
      POSTGRES_REPLICATION_PASSWORD: ${REPLICATION_PASSWORD}
    volumes:
      - postgres_replica_data:/var/lib/postgresql/data
    depends_on:
      - postgres-primary
    networks:
      - prod-network
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U ${DB_USER} -d device_maintenance"]
      interval: 30s
      timeout: 10s
      retries: 5

  # Redis Cluster
  redis-cluster:
    image: redis:7-alpine
    command: redis-server --cluster-enabled yes --cluster-config-file /etc/redis/cluster.conf --cluster-node-timeout 5000 --appendonly yes --cluster-announce-ip redis-cluster
    volumes:
      - redis_cluster_data:/data
      - ./redis-cluster.conf:/etc/redis/cluster.conf
    networks:
      - prod-network

  # InfluxDB Cluster
  influxdb:
    image: influxdb:2.7-alpine
    environment:
      DOCKER_INFLUXDB_INIT_MODE: setup
      DOCKER_INFLUXDB_INIT_USERNAME: ${INFLUXDB_USER}
      DOCKER_INFLUXDB_INIT_PASSWORD: ${INFLUXDB_PASSWORD}
      DOCKER_INFLUXDB_INIT_ORG: device-maintenance
      DOCKER_INFLUXDB_INIT_BUCKET: metrics
      DOCKER_INFLUXDB_INIT_ADMIN_TOKEN: ${INFLUXDB_TOKEN}
    volumes:
      - influxdb_data:/var/lib/influxdb2
      - influxdb_config:/etc/influxdb2
    networks:
      - prod-network

  # MinIO Cluster
  minio:
    image: minio/minio:RELEASE.2024-01-01T00-00-00Z
    environment:
      MINIO_ROOT_USER: ${MINIO_ROOT_USER}
      MINIO_ROOT_PASSWORD: ${MINIO_ROOT_PASSWORD}
    command: server /data --console-address ":9001"
    volumes:
      - minio_data:/data
      - minio_config:/root/.minio
    networks:
      - prod-network

  # Monitoring Stack
  prometheus:
    image: prom/prometheus:latest
    command:
      - '--config.file=/etc/prometheus/prometheus.yml'
      - '--storage.tsdb.path=/prometheus'
      - '--web.console.libraries=/etc/prometheus/console_libraries'
      - '--web.console.templates=/etc/prometheus/consoles'
      - '--storage.tsdb.retention.time=200h'
      - '--web.enable-lifecycle'
    volumes:
      - ./monitoring/prometheus.yml:/etc/prometheus/prometheus.yml
      - prometheus_data:/prometheus
    networks:
      - prod-network

  grafana:
    image: grafana/grafana:latest
    environment:
      - GF_SECURITY_ADMIN_USER=${GRAFANA_USER}
      - GF_SECURITY_ADMIN_PASSWORD=${GRAFANA_PASSWORD}
    volumes:
      - grafana_data:/var/lib/grafana
      - ./monitoring/grafana:/etc/grafana/provisioning
    depends_on:
      - prometheus
    networks:
      - prod-network

  # Alertmanager
  alertmanager:
    image: prom/alertmanager:latest
    command:
      - '--config.file=/etc/alertmanager/alertmanager.yml'
      - '--storage.path=/alertmanager'
    volumes:
      - ./monitoring/alertmanager.yml:/etc/alertmanager/alertmanager.yml
      - alertmanager_data:/alertmanager
    networks:
      - prod-network

  # Nginx Load Balancer
  nginx:
    image: nginx:alpine
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./nginx.prod.conf:/etc/nginx/nginx.conf
      - ./ssl:/etc/nginx/ssl
      - nginx_logs:/var/log/nginx
    depends_on:
      - api
      - device-service
    networks:
      - prod-network

volumes:
  postgres_primary_data:
  postgres_replica_data:
  redis_cluster_data:
  influxdb_data:
  influxdb_config:
  minio_data:
  minio_config:
  prometheus_data:
  grafana_data:
  alertmanager_data:
  nginx_logs:

networks:
  prod-network:
    driver: bridge
    ipam:
      config:
        - subnet: 172.20.0.0/16
```

---

## ☸️ Kubernetes Configuration

### 1. Namespace and RBAC

#### Namespace Configuration
```yaml
# deployments/k8s/namespace.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: device-maintenance
  labels:
    name: device-maintenance
    app: device-maintenance
```

#### Service Account and RBAC
```yaml
# deployments/k8s/rbac.yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: device-maintenance-sa
  namespace: device-maintenance

---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: device-maintenance-role
  namespace: device-maintenance
rules:
- apiGroups: [""]
  resources: ["pods", "services", "configmaps", "secrets"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
- apiGroups: ["apps"]
  resources: ["deployments", "replicasets"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]

---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: device-maintenance-rolebinding
  namespace: device-maintenance
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: device-maintenance-role
subjects:
- kind: ServiceAccount
  name: device-maintenance-sa
  namespace: device-maintenance
```

### 2. Configuration Management

#### ConfigMap
```yaml
# deployments/k8s/configmap.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: app-config
  namespace: device-maintenance
data:
  # Application configuration
  config.yaml: |
    app:
      name: "Device Maintenance System"
      version: "1.0.0"
      debug: false

    server:
      port: 8080
      metrics_port: 9090
      timeout: 30s

    database:
      host: "postgres-service"
      port: 5432
      name: "device_maintenance"
      max_connections: 25
      max_idle_connections: 5
      connection_lifetime: "5m"

    redis:
      host: "redis-service"
      port: 6379
      pool_size: 10
      database: 0

    jwt:
      issuer: "device-maintenance"
      access_token_duration: "1h"
      refresh_token_duration: "24h"

    logging:
      level: "info"
      format: "json"
      output: "stdout"

    security:
      bcrypt_cost: 12
      session_timeout: "1h"
      max_login_attempts: 5
      rate_limit_rpm: 60

  # Nginx configuration
  nginx.conf: |
    upstream api_backend {
        least_conn;
        server device-maintenance-api:8080 weight=1 max_fails=3 fail_timeout=30s;
    }

    upstream device_backend {
        least_conn;
        server device-maintenance-device:8081 weight=1 max_fails=3 fail_timeout=30s;
    }

    server {
        listen 80;
        server_name api.device-maintenance.com;

        location / {
            proxy_pass http://api_backend;
            proxy_http_version 1.1;
            proxy_set_header Upgrade $http_upgrade;
            proxy_set_header Connection "upgrade";
            proxy_set_header Host $host;
            proxy_set_header X-Real-IP $remote_addr;
            proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
            proxy_set_header X-Forwarded-Proto $scheme;

            proxy_connect_timeout 60s;
            proxy_send_timeout 60s;
            proxy_read_timeout 60s;
        }

        location /health {
            access_log off;
            return 200 "healthy\n";
            add_header Content-Type text/plain;
        }
    }

  # Prometheus configuration
  prometheus.yml: |
    global:
      scrape_interval: 15s
      evaluation_interval: 15s

    scrape_configs:
      - job_name: 'device-maintenance-api'
        static_configs:
          - targets: ['device-maintenance-api:9090']

      - job_name: 'device-maintenance-device'
        static_configs:
          - targets: ['device-maintenance-device:9091']

      - job_name: 'postgres'
        static_configs:
          - targets: ['postgres-exporter:9187']

      - job_name: 'redis'
        static_configs:
          - targets: ['redis-exporter:9121']

    rule_files:
      - 'alert_rules.yml'

    alerting:
      alertmanagers:
        - static_configs:
            - targets: ['alertmanager:9093']

  # Alert rules
  alert_rules.yml: |
    groups:
      - name: device-maintenance
        rules:
          - alert: HighCPUUsage
            expr: rate(process_cpu_seconds_total[5m]) > 0.8
            for: 2m
            labels:
              severity: warning
            annotations:
              summary: "High CPU usage detected"
              description: "CPU usage is above 80% for more than 2 minutes"

          - alert: HighMemoryUsage
            expr: process_resident_memory_bytes / 1024 / 1024 > 512
            for: 2m
            labels:
              severity: warning
            annotations:
              summary: "High memory usage detected"
              description: "Memory usage is above 512MB for more than 2 minutes"

          - alert: ServiceDown
            expr: up == 0
            for: 1m
            labels:
              severity: critical
            annotations:
              summary: "Service is down"
              description: "Service {{ $labels.instance }} is down"

  # Alertmanager configuration
  alertmanager.yml: |
    global:
      smtp_smarthost: 'localhost:587'
      smtp_from: 'alerts@device-maintenance.com'

    route:
      group_by: ['alertname', 'severity']
      group_wait: 10s
      group_interval: 10s
      repeat_interval: 1h
      receiver: 'web.hook'

    receivers:
      - name: 'web.hook'
        email_configs:
          - to: 'admin@device-maintenance.com'
            subject: 'Device Maintenance Alert'
```

#### Secrets
```yaml
# deployments/k8s/secret.yaml
apiVersion: v1
kind: Secret
metadata:
  name: app-secrets
  namespace: device-maintenance
type: Opaque
data:
  # Base64 encoded values (use: echo -n 'value' | base64)
  db-password: c2VjdXJlLWRiLXBhc3N3b3Jk
  jwt-secret: c2VjdXJlLWp3dC1zZWNyZXQta2V5
  encryption-key: c2VjdXJlLWVuY3J5cHRpb24ta2V5LTMyLWNoYXJz
  redis-password: c2VjdXJlLXJlZGlzLXBhc3N3b3Jk
  influxdb-token: c2VjdXJlLWluZmx1eGRiLXRva2Vu
  minio-access-key: bWluaW8tYWNjZXNzLWtleQ==
  minio-secret-key: bWluaW8tc2VjcmV0LWtleQ==
```

### 3. Database Deployments

#### PostgreSQL StatefulSet
```yaml
# deployments/k8s/postgres.yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: postgres-pvc
  namespace: device-maintenance
spec:
  accessModes:
    - ReadWriteOnce
  resources:
    requests:
      storage: 10Gi
  storageClassName: standard

---
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: postgres
  namespace: device-maintenance
spec:
  serviceName: postgres-service
  replicas: 1
  selector:
    matchLabels:
      app: postgres
  template:
    metadata:
      labels:
        app: postgres
    spec:
      serviceAccountName: device-maintenance-sa
      containers:
        - name: postgres
          image: postgres:15-alpine
          env:
            - name: POSTGRES_DB
              value: device_maintenance
            - name: POSTGRES_USER
              valueFrom:
                secretKeyRef:
                  name: app-secrets
                  key: db-user
            - name: POSTGRES_PASSWORD
              valueFrom:
                secretKeyRef:
                  name: app-secrets
                  key: db-password
          ports:
            - containerPort: 5432
          volumeMounts:
            - name: postgres-storage
              mountPath: /var/lib/postgresql/data
            - name: postgres-config
              mountPath: /etc/postgresql/postgresql.conf
              subPath: postgresql.conf
          resources:
            requests:
              memory: "1Gi"
              cpu: "500m"
            limits:
              memory: "2Gi"
              cpu: "1000m"
          livenessProbe:
            exec:
              command:
                - pg_isready
                - -U
                - $(POSTGRES_USER)
                - -d
                - $(POSTGRES_DB)
            initialDelaySeconds: 30
            periodSeconds: 10
          readinessProbe:
            exec:
              command:
                - pg_isready
                - -U
                - $(POSTGRES_USER)
                - -d
                - $(POSTGRES_DB)
            initialDelaySeconds: 5
            periodSeconds: 5
      volumes:
        - name: postgres-storage
          persistentVolumeClaim:
            claimName: postgres-pvc
        - name: postgres-config
          configMap:
            name: postgres-config

---
apiVersion: v1
kind: Service
metadata:
  name: postgres-service
  namespace: device-maintenance
spec:
  selector:
    app: postgres
  ports:
    - port: 5432
      targetPort: 5432
  clusterIP: None
```

#### Redis Deployment
```yaml
# deployments/k8s/redis.yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: redis-pvc
  namespace: device-maintenance
spec:
  accessModes:
    - ReadWriteOnce
  resources:
    requests:
      storage: 5Gi
  storageClassName: standard

---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: redis
  namespace: device-maintenance
spec:
  replicas: 1
  selector:
    matchLabels:
      app: redis
  template:
    metadata:
      labels:
        app: redis
    spec:
      serviceAccountName: device-maintenance-sa
      containers:
        - name: redis
          image: redis:7-alpine
          command:
            - redis-server
            - --appendonly yes
            - --requirepass $(REDIS_PASSWORD)
          env:
            - name: REDIS_PASSWORD
              valueFrom:
                secretKeyRef:
                  name: app-secrets
                  key: redis-password
          ports:
            - containerPort: 6379
          volumeMounts:
            - name: redis-storage
              mountPath: /data
          resources:
            requests:
              memory: "256Mi"
              cpu: "100m"
            limits:
              memory: "512Mi"
              cpu: "200m"
          livenessProbe:
            exec:
              command:
                - redis-cli
                - --no-auth-warning
                - -a
                - $(REDIS_PASSWORD)
                - ping
            initialDelaySeconds: 30
            periodSeconds: 10
          readinessProbe:
            exec:
              command:
                - redis-cli
                - --no-auth-warning
                - -a
                - $(REDIS_PASSWORD)
                - ping
            initialDelaySeconds: 5
            periodSeconds: 5
      volumes:
        - name: redis-storage
          persistentVolumeClaim:
            claimName: redis-pvc

---
apiVersion: v1
kind: Service
metadata:
  name: redis-service
  namespace: device-maintenance
spec:
  selector:
    app: redis
  ports:
    - port: 6379
      targetPort: 6379
```

### 4. Application Deployments

#### API Service Deployment
```yaml
# deployments/k8s/api-deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: device-maintenance-api
  namespace: device-maintenance
spec:
  replicas: 3
  selector:
    matchLabels:
      app: device-maintenance-api
  template:
    metadata:
      labels:
        app: device-maintenance-api
    spec:
      serviceAccountName: device-maintenance-sa
      containers:
        - name: api
          image: device-maintenance/api:latest
          imagePullPolicy: Always
          ports:
            - containerPort: 8080
              name: http
            - containerPort: 9090
              name: metrics
          env:
            - name: GO_ENV
              value: "production"
            - name: DB_HOST
              value: "postgres-service"
            - name: DB_PORT
              value: "5432"
            - name: DB_NAME
              value: "device_maintenance"
            - name: DB_USER
              valueFrom:
                secretKeyRef:
                  name: app-secrets
                  key: db-user
            - name: DB_PASSWORD
              valueFrom:
                secretKeyRef:
                  name: app-secrets
                  key: db-password
            - name: REDIS_HOST
              value: "redis-service"
            - name: REDIS_PORT
              value: "6379"
            - name: REDIS_PASSWORD
              valueFrom:
                secretKeyRef:
                  name: app-secrets
                  key: redis-password
            - name: JWT_SECRET
              valueFrom:
                secretKeyRef:
                  name: app-secrets
                  key: jwt-secret
            - name: ENCRYPTION_KEY
              valueFrom:
                secretKeyRef:
                  name: app-secrets
                  key: encryption-key
          volumeMounts:
            - name: config-volume
              mountPath: /app/configs
              readOnly: true
          resources:
            requests:
              memory: "256Mi"
              cpu: "250m"
            limits:
              memory: "512Mi"
              cpu: "500m"
          livenessProbe:
            httpGet:
              path: /health
              port: 8080
            initialDelaySeconds: 30
            periodSeconds: 10
            timeoutSeconds: 5
            failureThreshold: 3
          readinessProbe:
            httpGet:
              path: /ready
              port: 8080
            initialDelaySeconds: 5
            periodSeconds: 5
            timeoutSeconds: 3
            failureThreshold: 3
      volumes:
        - name: config-volume
          configMap:
            name: app-config

---
apiVersion: v1
kind: Service
metadata:
  name: device-maintenance-api
  namespace: device-maintenance
spec:
  selector:
    app: device-maintenance-api
  ports:
    - port: 8080
      targetPort: 8080
      name: http
    - port: 9090
      targetPort: 9090
      name: metrics
  type: ClusterIP
```

#### Device Service Deployment
```yaml
# deployments/k8s/device-deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: device-maintenance-device
  namespace: device-maintenance
spec:
  replicas: 2
  selector:
    matchLabels:
      app: device-maintenance-device
  template:
    metadata:
      labels:
        app: device-maintenance-device
    spec:
      serviceAccountName: device-maintenance-sa
      containers:
        - name: device-service
          image: device-maintenance/device-service:latest
          imagePullPolicy: Always
          ports:
            - containerPort: 8081
              name: http
            - containerPort: 9091
              name: metrics
          env:
            - name: GO_ENV
              value: "production"
            - name: DB_HOST
              value: "postgres-service"
            - name: DB_PORT
              value: "5432"
            - name: DB_NAME
              value: "device_maintenance"
            - name: DB_USER
              valueFrom:
                secretKeyRef:
                  name: app-secrets
                  key: db-user
            - name: DB_PASSWORD
              valueFrom:
                secretKeyRef:
                  name: app-secrets
                  key: db-password
            - name: REDIS_HOST
              value: "redis-service"
            - name: REDIS_PORT
              value: "6379"
            - name: REDIS_PASSWORD
              valueFrom:
                secretKeyRef:
                  name: app-secrets
                  key: redis-password
          volumeMounts:
            - name: config-volume
              mountPath: /app/configs
              readOnly: true
          resources:
            requests:
              memory: "128Mi"
              cpu: "100m"
            limits:
              memory: "256Mi"
              cpu: "250m"
          livenessProbe:
            httpGet:
              path: /health
              port: 8081
            initialDelaySeconds: 30
            periodSeconds: 10
            timeoutSeconds: 5
            failureThreshold: 3
          readinessProbe:
            httpGet:
              path: /ready
              port: 8081
            initialDelaySeconds: 5
            periodSeconds: 5
            timeoutSeconds: 3
            failureThreshold: 3
      volumes:
        - name: config-volume
          configMap:
            name: app-config

---
apiVersion: v1
kind: Service
metadata:
  name: device-maintenance-device
  namespace: device-maintenance
spec:
  selector:
    app: device-maintenance-device
  ports:
    - port: 8081
      targetPort: 8081
      name: http
    - port: 9091
      targetPort: 9091
      name: metrics
  type: ClusterIP
```

### 5. Monitoring Stack

#### Prometheus Deployment
```yaml
# deployments/k8s/monitoring.yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: prometheus-pvc
  namespace: device-maintenance
spec:
  accessModes:
    - ReadWriteOnce
  resources:
    requests:
      storage: 10Gi
  storageClassName: standard

---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: prometheus
  namespace: device-maintenance
spec:
  replicas: 1
  selector:
    matchLabels:
      app: prometheus
  template:
    metadata:
      labels:
        app: prometheus
    spec:
      serviceAccountName: device-maintenance-sa
      containers:
        - name: prometheus
          image: prom/prometheus:latest
          args:
            - '--config.file=/etc/prometheus/prometheus.yml'
            - '--storage.tsdb.path=/prometheus'
            - '--web.console.libraries=/etc/prometheus/console_libraries'
            - '--web.console.templates=/etc/prometheus/consoles'
            - '--storage.tsdb.retention.time=200h'
            - '--web.enable-lifecycle'
          ports:
            - containerPort: 9090
          volumeMounts:
            - name: prometheus-config
              mountPath: /etc/prometheus
            - name: prometheus-storage
              mountPath: /prometheus
          resources:
            requests:
              memory: "512Mi"
              cpu: "200m"
            limits:
              memory: "1Gi"
              cpu: "500m"
      volumes:
        - name: prometheus-config
          configMap:
            name: app-config
            items:
              - key: prometheus.yml
                path: prometheus.yml
              - key: alert_rules.yml
                path: alert_rules.yml
        - name: prometheus-storage
          persistentVolumeClaim:
            claimName: prometheus-pvc

---
apiVersion: v1
kind: Service
metadata:
  name: prometheus
  namespace: device-maintenance
spec:
  selector:
    app: prometheus
  ports:
    - port: 9090
      targetPort: 9090
  type: ClusterIP

---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: grafana
  namespace: device-maintenance
spec:
  replicas: 1
  selector:
    matchLabels:
      app: grafana
  template:
    metadata:
      labels:
        app: grafana
    spec:
      serviceAccountName: device-maintenance-sa
      containers:
        - name: grafana
          image: grafana/grafana:latest
          env:
            - name: GF_SECURITY_ADMIN_USER
              valueFrom:
                secretKeyRef:
                  name: app-secrets
                  key: grafana-user
            - name: GF_SECURITY_ADMIN_PASSWORD
              valueFrom:
                secretKeyRef:
                  name: app-secrets
                  key: grafana-password
          ports:
            - containerPort: 3000
          volumeMounts:
            - name: grafana-storage
              mountPath: /var/lib/grafana
          resources:
            requests:
              memory: "256Mi"
              cpu: "100m"
            limits:
              memory: "512Mi"
              cpu: "200m"
      volumes:
        - name: grafana-storage
          persistentVolumeClaim:
            claimName: grafana-pvc

---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: grafana-pvc
  namespace: device-maintenance
spec:
  accessModes:
    - ReadWriteOnce
  resources:
    requests:
      storage: 5Gi
  storageClassName: standard

---
apiVersion: v1
kind: Service
metadata:
  name: grafana
  namespace: device-maintenance
spec:
  selector:
    app: grafana
  ports:
    - port: 3000
      targetPort: 3000
  type: ClusterIP
```

### 6. Ingress Configuration

#### Kubernetes Ingress
```yaml
# deployments/k8s/ingress.yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: device-maintenance-ingress
  namespace: device-maintenance
  annotations:
    nginx.ingress.kubernetes.io/rewrite-target: /
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
    cert-manager.io/cluster-issuer: "letsencrypt-prod"
    nginx.ingress.kubernetes.io/proxy-body-size: "50m"
    nginx.ingress.kubernetes.io/proxy-read-timeout: "300"
    nginx.ingress.kubernetes.io/proxy-send-timeout: "300"
spec:
  tls:
    - hosts:
        - api.device-maintenance.com
        - monitor.device-maintenance.com
      secretName: device-maintenance-tls
  rules:
    - host: api.device-maintenance.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: device-maintenance-api
                port:
                  number: 8080

    - host: monitor.device-maintenance.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: grafana
                port:
                  number: 3000
```

### 7. Horizontal Pod Autoscaler

#### HPA Configuration
```yaml
# deployments/k8s/hpa.yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: device-maintenance-api-hpa
  namespace: device-maintenance
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: device-maintenance-api
  minReplicas: 3
  maxReplicas: 10
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 70
    - type: Resource
      resource:
        name: memory
        target:
          type: Utilization
          averageUtilization: 80
    - type: Pods
      pods:
        metric:
          name: http_requests_per_second
        target:
          type: AverageValue
          averageValue: 1000

---
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: device-maintenance-device-hpa
  namespace: device-maintenance
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: device-maintenance-device
  minReplicas: 2
  maxReplicas: 5
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 70
    - type: Resource
      resource:
        name: memory
        target:
          type: Utilization
          averageUtilization: 80
```

---

## 🔧 Environment Configuration

### 1. Environment Variables

#### Development Environment (.env.dev)
```bash
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_NAME=device_maintenance_dev
DB_USER=dev_user
DB_PASSWORD=dev_password

# Redis Configuration
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=dev_redis_password

# Security Configuration
JWT_SECRET=dev-jwt-secret-key-change-in-production
ENCRYPTION_KEY=dev-encryption-key-32-chars-change-me
BCRYPT_COST=10

# Application Configuration
GO_ENV=development
LOG_LEVEL=debug
SERVER_PORT=8080
METRICS_PORT=9090

# External Services
INFLUXDB_HOST=localhost
INFLUXDB_PORT=8086
INFLUXDB_TOKEN=dev-influxdb-token
MINIO_HOST=localhost
MINIO_PORT=9000
MINIO_ACCESS_KEY=minioadmin
MINIO_SECRET_KEY=minioadmin

# Email Configuration
SMTP_HOST=localhost
SMTP_PORT=587
SMTP_USER=
SMTP_PASSWORD=
```

#### Production Environment (.env.prod)
```bash
# Database Configuration
DB_HOST=postgres-primary
DB_PORT=5432
DB_NAME=device_maintenance
DB_USER=${DB_USER}
DB_PASSWORD=${DB_PASSWORD}

# Redis Configuration
REDIS_HOST=redis-cluster
REDIS_PORT=6379
REDIS_PASSWORD=${REDIS_PASSWORD}

# Security Configuration
JWT_SECRET=${JWT_SECRET}
ENCRYPTION_KEY=${ENCRYPTION_KEY}
BCRYPT_COST=12

# Application Configuration
GO_ENV=production
LOG_LEVEL=info
SERVER_PORT=8080
METRICS_PORT=9090

# External Services
INFLUXDB_HOST=influxdb
INFLUXDB_PORT=8086
INFLUXDB_TOKEN=${INFLUXDB_TOKEN}
MINIO_HOST=minio
MINIO_PORT=9000
MINIO_ACCESS_KEY=${MINIO_ACCESS_KEY}
MINIO_SECRET_KEY=${MINIO_SECRET_KEY}

# Email Configuration
SMTP_HOST=${SMTP_HOST}
SMTP_PORT=${SMTP_PORT}
SMTP_USER=${SMTP_USER}
SMTP_PASSWORD=${SMTP_PASSWORD}

# Monitoring Configuration
GRAFANA_USER=${GRAFANA_USER}
GRAFANA_PASSWORD=${GRAFANA_PASSWORD}
```

### 2. Configuration Management

#### Application Configuration Loading
```go
// internal/pkg/config/config.go
type Config struct {
    App struct {
        Name    string `yaml:"name" env:"APP_NAME" envDefault:"Device Maintenance System"`
        Version string `yaml:"version" env:"APP_VERSION" envDefault:"1.0.0"`
        Debug   bool   `yaml:"debug" env:"DEBUG" envDefault:"false"`
    } `yaml:"app"`

    Server struct {
        Port         int           `yaml:"port" env:"SERVER_PORT" envDefault:"8080"`
        MetricsPort  int           `yaml:"metrics_port" env:"METRICS_PORT" envDefault:"9090"`
        Timeout      time.Duration `yaml:"timeout" env:"SERVER_TIMEOUT" envDefault:"30s"`
        ReadTimeout  time.Duration `yaml:"read_timeout" env:"READ_TIMEOUT" envDefault:"30s"`
        WriteTimeout time.Duration `yaml:"write_timeout" env:"WRITE_TIMEOUT" envDefault:"30s"`
    } `yaml:"server"`

    Database struct {
        Host               string        `yaml:"host" env:"DB_HOST"`
        Port               int           `yaml:"port" env:"DB_PORT" envDefault:"5432"`
        Name               string        `yaml:"name" env:"DB_NAME"`
        User               string        `yaml:"user" env:"DB_USER"`
        Password           string        `yaml:"password" env:"DB_PASSWORD"`
        MaxConnections     int           `yaml:"max_connections" envDefault:"25"`
        MaxIdleConnections int           `yaml:"max_idle_connections" envDefault:"5"`
        ConnectionLifetime time.Duration `yaml:"connection_lifetime" envDefault:"5m"`
    } `yaml:"database"`

    Redis struct {
        Host     string `yaml:"host" env:"REDIS_HOST"`
        Port     int    `yaml:"port" env:"REDIS_PORT" envDefault:"6379"`
        Password string `yaml:"password" env:"REDIS_PASSWORD"`
        Database int    `yaml:"database" envDefault:"0"`
        PoolSize int    `yaml:"pool_size" envDefault:"10"`
    } `yaml:"redis"`

    Security struct {
        JWTSecret           string        `yaml:"jwt_secret" env:"JWT_SECRET"`
        EncryptionKey       string        `yaml:"encryption_key" env:"ENCRYPTION_KEY"`
        BCryptCost          int           `yaml:"bcrypt_cost" env:"BCRYPT_COST" envDefault:"12"`
        SessionTimeout      time.Duration `yaml:"session_timeout" env:"SESSION_TIMEOUT" envDefault:"1h"`
        MaxLoginAttempts    int           `yaml:"max_login_attempts" env:"MAX_LOGIN_ATTEMPTS" envDefault:"5"`
        RateLimitRPM        int           `yaml:"rate_limit_rpm" env:"RATE_LIMIT_RPM" envDefault:"60"`
    } `yaml:"security"`

    Logging struct {
        Level   string `yaml:"level" env:"LOG_LEVEL" envDefault:"info"`
        Format  string `yaml:"format" env:"LOG_FORMAT" envDefault:"json"`
        Output  string `yaml:"output" env:"LOG_OUTPUT" envDefault:"stdout"`
    } `yaml:"logging"`

    Monitoring struct {
        Enabled    bool   `yaml:"enabled" env:"MONITORING_ENABLED" envDefault:"true"`
        MetricsURL string `yaml:"metrics_url" env:"METRICS_URL" envDefault:"/metrics"`
    } `yaml:"monitoring"`
}

func LoadConfig(configPath string) (*Config, error) {
    var config Config

    // Load from YAML file if provided
    if configPath != "" {
        data, err := os.ReadFile(configPath)
        if err != nil {
            return nil, fmt.Errorf("failed to read config file: %w", err)
        }

        if err := yaml.Unmarshal(data, &config); err != nil {
            return nil, fmt.Errorf("failed to parse config file: %w", err)
        }
    }

    // Override with environment variables
    if err := env.Parse(&config); err != nil {
        return nil, fmt.Errorf("failed to parse environment variables: %w", err)
    }

    // Validate configuration
    if err := validateConfig(&config); err != nil {
        return nil, fmt.Errorf("configuration validation failed: %w", err)
    }

    return &config, nil
}

func validateConfig(config *Config) error {
    if config.Database.Host == "" {
        return fmt.Errorf("database host is required")
    }

    if config.Database.Name == "" {
        return fmt.Errorf("database name is required")
    }

    if config.Redis.Host == "" {
        return fmt.Errorf("redis host is required")
    }

    if config.Security.JWTSecret == "" {
        return fmt.Errorf("JWT secret is required")
    }

    if config.Security.EncryptionKey == "" {
        return fmt.Errorf("encryption key is required")
    }

    if len(config.Security.EncryptionKey) != 32 {
        return fmt.Errorf("encryption key must be 32 characters long")
    }

    return nil
}
```

---

## 🚀 Deployment Scripts

### 1. Build Script
```bash
#!/bin/bash
# scripts/build.sh

set -e

echo "🚀 Building Device Maintenance System..."

# Get script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

# Load environment variables
if [ -f "$PROJECT_ROOT/.env" ]; then
    source "$PROJECT_ROOT/.env"
fi

# Set build variables
BUILD_TIME=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
GIT_COMMIT=$(git rev-parse --short HEAD)
VERSION=${VERSION:-"dev"}

echo "📦 Build Configuration:"
echo "   Version: $VERSION"
echo "   Commit: $GIT_COMMIT"
echo "   Build Time: $BUILD_TIME"

# Create build directory
mkdir -p "$PROJECT_ROOT/build"

# Build API service
echo "🏗️  Building API service..."
cd "$PROJECT_ROOT"
CGO_ENABLED=0 GOOS=linux go build \
    -ldflags "-X main.Version=$VERSION -X main.GitCommit=$GIT_COMMIT -X main.BuildTime=$BUILD_TIME" \
    -a -installsuffix cgo \
    -o build/api-server \
    ./cmd/api/main.go

# Build device service
echo "🏗️  Building device service..."
CGO_ENABLED=0 GOOS=linux go build \
    -ldflags "-X main.Version=$VERSION -X main.GitCommit=$GIT_COMMIT -X main.BuildTime=$BUILD_TIME" \
    -a -installsuffix cgo \
    -o build/device-service \
    ./cmd/device-service/main.go

# Build command-line tools
echo "🔧 Building command-line tools..."
CGO_ENABLED=0 GOOS=linux go build \
    -ldflags "-X main.Version=$VERSION -X main.GitCommit=$GIT_COMMIT -X main.BuildTime=$BUILD_TIME" \
    -a -installsuffix cgo \
    -o build/migrate \
    ./cmd/migrate/main.go

echo "✅ Build completed successfully!"
echo "📁 Binaries available in: $PROJECT_ROOT/build/"

# List built artifacts
ls -la "$PROJECT_ROOT/build/"
```

### 2. Docker Build Script
```bash
#!/bin/bash
# scripts/docker-build.sh

set -e

echo "🐳 Building Docker images..."

# Get script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

# Load environment variables
if [ -f "$PROJECT_ROOT/.env" ]; then
    source "$PROJECT_ROOT/.env"
fi

# Set build variables
REGISTRY=${REGISTRY:-"device-maintenance"}
VERSION=${VERSION:-"latest"}

echo "📦 Docker Build Configuration:"
echo "   Registry: $REGISTRY"
echo "   Version: $VERSION"

# Build API service image
echo "🏗️  Building API service image..."
cd "$PROJECT_ROOT"
docker build \
    --build-arg VERSION=$VERSION \
    --build-arg GIT_COMMIT=$(git rev-parse --short HEAD) \
    --build-arg BUILD_TIME=$(date -u +"%Y-%m-%dT%H:%M:%SZ") \
    -t $REGISTRY/api:$VERSION \
    -f deployments/docker/Dockerfile.api .

# Build device service image
echo "🏗️  Building device service image..."
docker build \
    --build-arg VERSION=$VERSION \
    --build-arg GIT_COMMIT=$(git rev-parse --short HEAD) \
    --build-arg BUILD_TIME=$(date -u +"%Y-%m-%dT%H:%M:%SZ") \
    -t $REGISTRY/device-service:$VERSION \
    -f deployments/docker/Dockerfile.device .

# Tag images with 'latest' if VERSION is not 'latest'
if [ "$VERSION" != "latest" ]; then
    docker tag $REGISTRY/api:$VERSION $REGISTRY/api:latest
    docker tag $REGISTRY/device-service:$VERSION $REGISTRY/device-service:latest
fi

echo "✅ Docker images built successfully!"
echo "🐳 Images:"
echo "   $REGISTRY/api:$VERSION"
echo "   $REGISTRY/device-service:$VERSION"

# List images
docker images | grep device-maintenance
```

### 3. Kubernetes Deployment Script
```bash
#!/bin/bash
# scripts/k8s-deploy.sh

set -e

echo "☸️  Deploying to Kubernetes..."

# Get script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

# Configuration
KUBECONFIG=${KUBECONFIG:-"$HOME/.kube/config"}
NAMESPACE=${NAMESPACE:-"device-maintenance"}
ENVIRONMENT=${ENVIRONMENT:-"staging"}
REGISTRY=${REGISTRY:-"device-maintenance"}
VERSION=${VERSION:-"latest"}

echo "📦 Deployment Configuration:"
echo "   Namespace: $NAMESPACE"
echo "   Environment: $ENVIRONMENT"
echo "   Registry: $REGISTRY"
echo "   Version: $VERSION"

# Check kubectl connection
echo "🔍 Checking kubectl connection..."
if ! kubectl cluster-info >/dev/null 2>&1; then
    echo "❌ Unable to connect to Kubernetes cluster"
    exit 1
fi

# Create namespace if it doesn't exist
echo "🏗️  Creating namespace..."
kubectl apply -f "$PROJECT_ROOT/deployments/k8s/namespace.yaml"

# Apply RBAC
echo "🔐 Applying RBAC configuration..."
kubectl apply -f "$PROJECT_ROOT/deployments/k8s/rbac.yaml"

# Create or update ConfigMap
echo "⚙️  Creating ConfigMap..."
kubectl create configmap app-config \
    --from-file="$PROJECT_ROOT/deployments/k8s/configmap.yaml" \
    --namespace=$NAMESPACE \
    --dry-run=client -o yaml | kubectl apply -f -

# Create or update Secrets
echo "🔐 Creating Secrets..."
if [ -f "$PROJECT_ROOT/.env.$ENVIRONMENT" ]; then
    kubectl create secret generic app-secrets \
        --from-env-file="$PROJECT_ROOT/.env.$ENVIRONMENT" \
        --namespace=$NAMESPACE \
        --dry-run=client -o yaml | kubectl apply -f -
else
    echo "⚠️  Environment file not found: $PROJECT_ROOT/.env.$ENVIRONMENT"
    echo "Please create it before deploying"
    exit 1
fi

# Deploy database
echo "🗄️  Deploying database..."
kubectl apply -f "$PROJECT_ROOT/deployments/k8s/postgres.yaml"
kubectl apply -f "$PROJECT_ROOT/deployments/k8s/redis.yaml"

# Wait for database to be ready
echo "⏳ Waiting for database to be ready..."
kubectl wait --for=condition=ready pod -l app=postgres -n $NAMESPACE --timeout=300s
kubectl wait --for=condition=ready pod -l app=redis -n $NAMESPACE --timeout=120s

# Run database migrations
echo "🔄 Running database migrations..."
kubectl run migrate-job \
    --image=$REGISTRY/migrate:$VERSION \
    --namespace=$NAMESPACE \
    --restart=Never \
    --env="DB_HOST=postgres-service" \
    --env="DB_PORT=5432" \
    --env="DB_NAME=device_maintenance" \
    --env="DB_USER=$(kubectl get secret app-secrets -n $NAMESPACE -o jsonpath='{.data.db-user}' | base64 -d)" \
    --env="DB_PASSWORD=$(kubectl get secret app-secrets -n $NAMESPACE -o jsonpath='{.data.db-password}' | base64 -d)"

# Wait for migration to complete
kubectl wait --for=condition=complete job/migrate-job -n $NAMESPACE --timeout=300s
kubectl delete job migrate-job -n $NAMESPACE

# Deploy applications
echo "🚀 Deploying applications..."
sed "s|device-maintenance/api:latest|$REGISTRY/api:$VERSION|g" "$PROJECT_ROOT/deployments/k8s/api-deployment.yaml" | kubectl apply -f -
sed "s|device-maintenance/device-service:latest|$REGISTRY/device-service:$VERSION|g" "$PROJECT_ROOT/deployments/k8s/device-deployment.yaml" | kubectl apply -f -

# Deploy monitoring
echo "📊 Deploying monitoring stack..."
kubectl apply -f "$PROJECT_ROOT/deployments/k8s/monitoring.yaml"

# Deploy Ingress
echo "🌐 Deploying Ingress..."
kubectl apply -f "$PROJECT_ROOT/deployments/k8s/ingress.yaml"

# Deploy HPA
echo "📈 Deploying Horizontal Pod Autoscaler..."
kubectl apply -f "$PROJECT_ROOT/deployments/k8s/hpa.yaml"

# Wait for deployments to be ready
echo "⏳ Waiting for deployments to be ready..."
kubectl wait --for=condition=available deployment/device-maintenance-api -n $NAMESPACE --timeout=600s
kubectl wait --for=condition=available deployment/device-maintenance-device -n $NAMESPACE --timeout=300s

# Get deployment status
echo "✅ Deployment completed successfully!"
echo ""
echo "📊 Deployment Status:"
kubectl get pods -n $NAMESPACE
echo ""
echo "🔗 Services:"
kubectl get svc -n $NAMESPACE
echo ""
echo "🌐 Ingress:"
kubectl get ingress -n $NAMESPACE

# Get external URLs
echo ""
echo "🌐 External URLs:"
if kubectl get ingress device-maintenance-ingress -n $NAMESPACE >/dev/null 2>&1; then
    echo "   API: https://api.device-maintenance.com"
    echo "   Monitoring: https://monitor.device-maintenance.com"
fi
```

### 4. Rollback Script
```bash
#!/bin/bash
# scripts/rollback.sh

set -e

echo "🔄 Rolling back deployment..."

# Configuration
NAMESPACE=${NAMESPACE:-"device-maintenance"}
SERVICE=${1:-"api"}
TARGET_VERSION=${2:-""}

if [ -z "$TARGET_VERSION" ]; then
    echo "❌ Target version is required"
    echo "Usage: $0 <service> <version>"
    echo "Example: $0 api v1.0.1"
    exit 1
fi

echo "📦 Rollback Configuration:"
echo "   Namespace: $NAMESPACE"
echo "   Service: $SERVICE"
echo "   Target Version: $TARGET_VERSION"

# Get current deployment
echo "🔍 Getting current deployment..."
kubectl get deployment "device-maintenance-$SERVICE" -n $NAMESPACE

# Rollback deployment
echo "🔄 Rolling back to version $TARGET_VERSION..."
kubectl set image deployment/"device-maintenance-$SERVICE" \
    "$SERVICE=device-maintenance/$SERVICE:$TARGET_VERSION" \
    -n $NAMESPACE

# Watch rollout status
echo "👀 Watching rollout status..."
kubectl rollout status deployment/"device-maintenance-$SERVICE" -n $NAMESPACE

echo "✅ Rollback completed successfully!"
echo "📊 Current pods:"
kubectl get pods -l app="device-maintenance-$SERVICE" -n $NAMESPACE
```

---

## 🔍 Health Checks and Monitoring

### 1. Health Check Endpoints

#### Health Check Implementation
```go
// internal/pkg/health/health.go
type HealthChecker struct {
    db     *gorm.DB
    redis  *redis.Client
    config *config.Config
}

type HealthStatus struct {
    Status  string            `json:"status"`
    Version string            `json:"version"`
    Checks map[string]Check `json:"checks"`
    Timestamp time.Time      `json:"timestamp"`
}

type Check struct {
    Status  string `json:"status"`
    Message string `json:"message,omitempty"`
    Latency int64  `json:"latency_ms"`
}

func NewHealthChecker(db *gorm.DB, redis *redis.Client, config *config.Config) *HealthChecker {
    return &HealthChecker{
        db:     db,
        redis:  redis,
        config: config,
    }
}

func (hc *HealthChecker) Check(ctx context.Context) *HealthStatus {
    status := &HealthStatus{
        Version:   hc.config.App.Version,
        Timestamp: time.Now(),
        Checks:    make(map[string]Check),
    }

    // Check database
    if err := hc.checkDatabase(ctx); err != nil {
        status.Checks["database"] = Check{
            Status:  "unhealthy",
            Message: err.Error(),
        }
        status.Status = "unhealthy"
    } else {
        status.Checks["database"] = Check{
            Status:  "healthy",
            Latency: 0,
        }
    }

    // Check Redis
    if err := hc.checkRedis(ctx); err != nil {
        status.Checks["redis"] = Check{
            Status:  "unhealthy",
            Message: err.Error(),
        }
        status.Status = "unhealthy"
    } else {
        status.Checks["redis"] = Check{
            Status:  "healthy",
            Latency: 0,
        }
    }

    // Set overall status
    if status.Status == "" {
        status.Status = "healthy"
    }

    return status
}

func (hc *HealthChecker) checkDatabase(ctx context.Context) error {
    start := time.Now()

    sqlDB, err := hc.db.DB()
    if err != nil {
        return err
    }

    if err := sqlDB.PingContext(ctx); err != nil {
        return err
    }

    // Simple query to test database
    var result int
    if err := hc.db.WithContext(ctx).Raw("SELECT 1").Scan(&result).Error; err != nil {
        return err
    }

    if result != 1 {
        return fmt.Errorf("database query returned unexpected result: %d", result)
    }

    return nil
}

func (hc *HealthChecker) checkRedis(ctx context.Context) error {
    start := time.Now()

    if err := hc.redis.Ping(ctx).Err(); err != nil {
        return err
    }

    return nil
}

// HTTP handler
func (hc *HealthChecker) HTTPHandler(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()

    status := hc.Check(ctx)

    w.Header().Set("Content-Type", "application/json")

    if status.Status == "healthy" {
        w.WriteHeader(http.StatusOK)
    } else {
        w.WriteHeader(http.StatusServiceUnavailable)
    }

    json.NewEncoder(w).Encode(status)
}

// Ready check for Kubernetes
func (hc *HealthChecker) ReadyHandler(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()

    status := hc.Check(ctx)

    // For readiness, we can be more lenient
    // Maybe some services are not critical for startup
    ready := true

    if status.Checks["database"].Status != "healthy" {
        ready = false
    }

    w.Header().Set("Content-Type", "application/json")

    if ready {
        w.WriteHeader(http.StatusOK)
        json.NewEncoder(w).Encode(map[string]string{"status": "ready"})
    } else {
        w.WriteHeader(http.StatusServiceUnavailable)
        json.NewEncoder(w).Encode(map[string]string{"status": "not ready"})
    }
}

// Live check for Kubernetes
func (hc *HealthChecker) LiveHandler(w http.ResponseWriter, r *http.Request) {
    // For liveness, just check if the process is running
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(map[string]string{"status": "alive"})
}
```

### 2. Metrics Collection

#### Prometheus Metrics
```go
// internal/pkg/metrics/metrics.go
type Metrics struct {
    // HTTP metrics
    HTTPRequestsTotal    *prometheus.CounterVec
    HTTPDuration        *prometheus.HistogramVec
    HTTPResponseSize    *prometheus.HistogramVec

    // Database metrics
    DatabaseConnections *prometheus.GaugeVec
    DatabaseQueries     *prometheus.CounterVec
    DatabaseDuration    *prometheus.HistogramVec

    // Redis metrics
    RedisCommands       *prometheus.CounterVec
    RedisDuration       *prometheus.HistogramVec
    RedisConnections    *prometheus.GaugeVec

    // Business metrics
    DeviceConnections   *prometheus.GaugeVec
    CommandExecutions   *prometheus.CounterVec
    UpgradeJobs         *prometheus.GaugeVec

    // System metrics
    GoRoutines         prometheus.Gauge
    GoMemory          prometheus.Gauge
    Uptime            prometheus.Counter
}

func NewMetrics() *Metrics {
    m := &Metrics{
        // HTTP metrics
        HTTPRequestsTotal: prometheus.NewCounterVec(
            prometheus.CounterOpts{
                Name: "http_requests_total",
                Help: "Total number of HTTP requests",
            },
            []string{"method", "endpoint", "status"},
        ),

        HTTPDuration: prometheus.NewHistogramVec(
            prometheus.HistogramOpts{
                Name:    "http_request_duration_seconds",
                Help:    "HTTP request duration in seconds",
                Buckets: prometheus.DefBuckets,
            },
            []string{"method", "endpoint"},
        ),

        HTTPResponseSize: prometheus.NewHistogramVec(
            prometheus.HistogramOpts{
                Name:    "http_response_size_bytes",
                Help:    "HTTP response size in bytes",
                Buckets: []float64{100, 1000, 10000, 100000, 1000000},
            },
            []string{"method", "endpoint"},
        ),

        // Database metrics
        DatabaseConnections: prometheus.NewGaugeVec(
            prometheus.GaugeOpts{
                Name: "database_connections",
                Help: "Number of active database connections",
            },
            []string{"type"},
        ),

        DatabaseQueries: prometheus.NewCounterVec(
            prometheus.CounterOpts{
                Name: "database_queries_total",
                Help: "Total number of database queries",
            },
            []string{"operation", "table"},
        ),

        DatabaseDuration: prometheus.NewHistogramVec(
            prometheus.HistogramOpts{
                Name:    "database_query_duration_seconds",
                Help:    "Database query duration in seconds",
                Buckets: prometheus.DefBuckets,
            },
            []string{"operation", "table"},
        ),

        // Redis metrics
        RedisCommands: prometheus.NewCounterVec(
            prometheus.CounterOpts{
                Name: "redis_commands_total",
                Help: "Total number of Redis commands",
            },
            []string{"command"},
        ),

        RedisDuration: prometheus.NewHistogramVec(
            prometheus.HistogramOpts{
                Name:    "redis_command_duration_seconds",
                Help:    "Redis command duration in seconds",
                Buckets: prometheus.DefBuckets,
            },
            []string{"command"},
        ),

        RedisConnections: prometheus.NewGaugeVec(
            prometheus.GaugeOpts{
                Name: "redis_connections",
                Help: "Number of active Redis connections",
            },
            []string{"type"},
        ),

        // Business metrics
        DeviceConnections: prometheus.NewGaugeVec(
            prometheus.GaugeOpts{
                Name: "device_connections_active",
                Help: "Number of active device connections",
            },
            []string{"status", "type"},
        ),

        CommandExecutions: prometheus.NewCounterVec(
            prometheus.CounterOpts{
                Name: "command_executions_total",
                Help: "Total number of command executions",
            },
            []string{"status", "device_type"},
        ),

        UpgradeJobs: prometheus.NewGaugeVec(
            prometheus.GaugeOpts{
                Name: "upgrade_jobs_active",
                Help: "Number of active upgrade jobs",
            },
            []string{"status"},
        ),

        // System metrics
        GoRoutines: prometheus.NewGauge(
            prometheus.GaugeOpts{
                Name: "go_goroutines",
                Help: "Number of goroutines",
            },
        ),

        GoMemory: prometheus.NewGauge(
            prometheus.GaugeOpts{
                Name: "go_memory_bytes",
                Help: "Go memory usage in bytes",
            },
        ),

        Uptime: prometheus.NewCounter(
            prometheus.CounterOpts{
                Name: "uptime_seconds",
                Help: "Application uptime in seconds",
            },
        ),
    }

    // Register metrics
    prometheus.MustRegister(m.HTTPRequestsTotal)
    prometheus.MustRegister(m.HTTPDuration)
    prometheus.MustRegister(m.HTTPResponseSize)
    prometheus.MustRegister(m.DatabaseConnections)
    prometheus.MustRegister(m.DatabaseQueries)
    prometheus.MustRegister(m.DatabaseDuration)
    prometheus.MustRegister(m.RedisCommands)
    prometheus.MustRegister(m.RedisDuration)
    prometheus.MustRegister(m.RedisConnections)
    prometheus.MustRegister(m.DeviceConnections)
    prometheus.MustRegister(m.CommandExecutions)
    prometheus.MustRegister(m.UpgradeJobs)
    prometheus.MustRegister(m.GoRoutines)
    prometheus.MustRegister(m.GoMemory)
    prometheus.MustRegister(m.Uptime)

    return m
}

// Middleware for HTTP metrics
func (m *Metrics) HTTPMiddleware() func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            start := time.Now()

            // Wrap response writer to capture status code and size
            ww := &responseWriter{w, http.StatusOK, 0}

            defer func() {
                duration := time.Since(start).Seconds()

                m.HTTPRequestsTotal.WithLabelValues(
                    r.Method,
                    r.URL.Path,
                    strconv.Itoa(ww.status),
                ).Inc()

                m.HTTPDuration.WithLabelValues(
                    r.Method,
                    r.URL.Path,
                ).Observe(duration)

                m.HTTPResponseSize.WithLabelValues(
                    r.Method,
                    r.URL.Path,
                ).Observe(float64(ww.size))
            }()

            next.ServeHTTP(ww, r)
        })
    }
}

type responseWriter struct {
    http.ResponseWriter
    status int
    size   int
}

func (rw *responseWriter) WriteHeader(code int) {
    rw.status = code
    rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
    size, err := rw.ResponseWriter.Write(b)
    rw.size += size
    return size, err
}
```

This comprehensive deployment configuration provides a complete setup for development, staging, and production environments with proper security, monitoring, and scalability considerations.