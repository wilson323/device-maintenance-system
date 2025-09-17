# Build stage
FROM golang:1.21-alpine AS builder

# Set working directory
WORKDIR /app

# Install required packages
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o api cmd/api/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o migration cmd/migration/main.go

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS
RUN apk --no-cache add ca-certificates tzdata

# Set working directory
WORKDIR /root/

# Copy binaries from builder
COPY --from=builder /app/api .
COPY --from=builder /app/migration .

# Copy configuration files
COPY configs/ ./configs/
COPY migrations/ ./migrations/

# Expose ports
EXPOSE 8080 9090

# Environment variables
ENV SERVER_PORT=8080
ENV GRPC_PORT=9090
ENV DB_HOST=localhost
ENV DB_PORT=5432
ENV DB_USER=admin
ENV DB_PASSWORD=secret
ENV DB_NAME=device_maintenance
ENV REDIS_HOST=localhost
ENV REDIS_PORT=6379
ENV REDIS_PASSWORD=
ENV JWT_SECRET=your-super-secret-jwt-key
ENV JWT_EXPIRY=24h
ENV LOG_LEVEL=info
ENV LOG_FORMAT=text
ENV WORKERS=5
ENV COMMAND_QUEUE_SIZE=100

# Run the application
CMD ["./api"]