# Device Maintenance System - Test Documentation

## Overview

This document provides comprehensive documentation for the test suite of the Device Maintenance System. The test suite ensures the reliability, security, and performance of the system through multiple testing strategies.

## Test Structure

```
tests/
├── config/          # Test configuration files
├── data/            # Test data factories
├── unit/            # Unit tests
│   ├── device/      # Device service tests
│   ├── command/     # Command service tests
│   ├── auth/        # Authentication service tests
│   └── websocket/   # WebSocket handler tests
├── integration/     # Integration tests
│   ├── api/         # REST API tests
│   ├── grpc/        # gRPC API tests
│   └── websocket/   # WebSocket integration tests
├── e2e/            # End-to-end tests
│   ├── scenarios/   # Complete workflow scenarios
│   └── client/      # Client application tests
├── performance/    # Performance tests
│   ├── connection/  # Connection handling tests
│   └── command/     # Command execution tests
└── security/       # Security tests
    ├── auth/        # Authentication security tests
    ├── api/         # API security tests
    └── encryption/  # Encryption security tests
```

## Test Categories

### 1. Unit Tests

**Purpose**: Test individual components in isolation

**Location**: `tests/unit/`

**Coverage**:
- Device service operations
- Command execution logic
- Authentication and authorization
- WebSocket handlers
- Repository operations
- Service layer business logic

**Key Features**:
- Mock implementations for external dependencies
- Isolated component testing
- Fast execution (milliseconds)
- High coverage of business logic

**Running Unit Tests**:
```bash
# Run all unit tests
go test -v ./tests/unit/...

# Run with coverage
go test -v -coverprofile=coverage.out ./tests/unit/...
go tool cover -html=coverage.out -o coverage.html

# Run specific test category
go test -v ./tests/unit/device/
```

### 2. Integration Tests

**Purpose**: Test interactions between components

**Location**: `tests/integration/`

**Coverage**:
- REST API endpoints
- gRPC service endpoints
- WebSocket communication
- Database operations
- Redis caching
- External service integrations

**Key Features**:
- Real database connections
- Service-to-service communication
- API contract validation
- Data persistence testing
- Middleware validation

**Running Integration Tests**:
```bash
# Run all integration tests
INTEGRATION_TEST=true go test -v ./tests/integration/...

# Run with Docker services
docker-compose -f docker-compose.test.yml up -d
INTEGRATION_TEST=true go test -v ./tests/integration/...
docker-compose -f docker-compose.test.yml down
```

### 3. End-to-End Tests

**Purpose**: Test complete user workflows

**Location**: `tests/e2e/`

**Coverage**:
- Complete user authentication flows
- Device connection workflows
- Command execution scenarios
- Real-time communication
- Error handling scenarios
- Client-server interactions

**Key Features**:
- Full application stack
- Real browser interactions
- User scenario simulation
- Performance under load
- Cross-component validation

**Running E2E Tests**:
```bash
# Run all E2E tests
E2E_TEST=true go test -v ./tests/e2e/...

# Run specific scenario
E2E_TEST=true go test -v ./tests/e2e/scenarios/
```

### 4. Performance Tests

**Purpose**: Test system performance under load

**Location**: `tests/performance/`

**Coverage**:
- Concurrent connection handling
- Command execution performance
- WebSocket message throughput
- Database query performance
- Memory usage patterns
- Response time metrics

**Key Features**:
- Load testing
- Benchmarking
- Resource monitoring
- Performance regression detection
- Scalability validation

**Running Performance Tests**:
```bash
# Run performance benchmarks
PERFORMANCE_TEST=true go test -v -bench=. -benchmem ./tests/performance/...

# Run with specific duration
PERFORMANCE_TEST=true go test -v -bench=. -benchtime=30s ./tests/performance/
```

### 5. Security Tests

**Purpose**: Test security vulnerabilities and protections

**Location**: `tests/security/`

**Coverage**:
- Authentication bypass attempts
- SQL injection attacks
- Cross-site scripting (XSS)
- Cross-site request forgery (CSRF)
- Brute force attacks
- Encryption/decryption security
- Input validation
- Authorization bypass

**Key Features**:
- Vulnerability simulation
- Security regression testing
- Compliance validation
- Penetration testing
- Data protection validation

**Running Security Tests**:
```bash
# Run all security tests
SECURITY_TEST=true go test -v ./tests/security/...

# Run with security scanning
gosec ./...
```

## Test Configuration

### Environment Variables

```bash
# General test configuration
TEST_SERVER_HOST=localhost
TEST_SERVER_PORT=8080
TEST_SERVER_GRPC_PORT=9090
TEST_SERVER_WS_PORT=8081

# Database configuration
TEST_DB_HOST=localhost
TEST_DB_PORT=5432
TEST_DB_USER=testuser
TEST_DB_PASSWORD=testpass
TEST_DB_NAME=testdb

# Redis configuration
TEST_REDIS_HOST=localhost
TEST_REDIS_PORT=6379

# Authentication configuration
TEST_JWT_SECRET=test-secret-key
TEST_JWT_EXPIRATION=24h

# Test execution configuration
TEST_TIMEOUT=30s
TEST_PARALLEL=4
TEST_DATA_PATH=./tests/data
TEST_REPORT_PATH=./test-reports

# Test type flags
INTEGRATION_TEST=false
PERFORMANCE_TEST=false
SECURITY_TEST=false
E2E_TEST=false
```

### Test Data

**Location**: `tests/data/`

**Components**:
- `factory.go`: Test data factory for creating test objects
- Pre-defined test users, devices, commands, and audit logs
- Random data generation utilities
- Data cleanup functions

**Test Data Factory Usage**:
```go
// Create test factory
factory := NewTestDataFactory(db)

// Create complete test data set
err := factory.CreateTestData()

// Create individual test objects
user, err := factory.CreateUser("testuser", "test@example.com", "operator")
device, err := factory.CreateDevice("Test Device", "192.168.1.100", 22, "ssh")
```

## Test Dependencies

### External Services

**Database**: PostgreSQL 15+
**Cache**: Redis 7+
**Message Queue**: (Optional) RabbitMQ
**Monitoring**: (Optional) Prometheus/Grafana

### Go Dependencies

```go
require (
    github.com/stretchr/testify v1.8.4
    github.com/golang/mock v1.6.0
    github.com/ory/dockertest/v3 v3.10.0
    github.com/lib/pq v1.10.9
    github.com/go-redis/redis/v8 v8.11.5
    gorm.io/gorm v1.25.4
    gorm.io/driver/postgres v1.5.2
)
```

### Tool Dependencies

```bash
# Testing tools
go install github.com/golang/mock/mockgen@latest
go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest

# Code quality tools
go install golang.org/x/tools/cmd/goimports@latest
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

## Test Execution

### Running All Tests

```bash
# Setup test environment
docker-compose -f docker-compose.test.yml up -d

# Run all test categories
./scripts/run-all-tests.sh

# Cleanup
docker-compose -f docker-compose.test.yml down
```

### Running Specific Test Categories

```bash
# Unit tests only
go test -v ./tests/unit/...

# Integration tests only
INTEGRATION_TEST=true go test -v ./tests/integration/...

# Performance tests only
PERFORMANCE_TEST=true go test -v -bench=. ./tests/performance/...

# Security tests only
SECURITY_TEST=true go test -v ./tests/security/...

# E2E tests only
E2E_TEST=true go test -v ./tests/e2e/...
```

### Running Tests with Coverage

```bash
# Generate coverage report
go test -v -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html

# Generate coverage for specific packages
go test -v -coverprofile=coverage.out ./tests/unit/...
go test -v -coverprofile=coverage-integration.out ./tests/integration/...
```

## Test Reports

### Report Location

All test reports are generated in: `test-reports/`

### Report Types

- **Unit Test Reports**: `test-reports/unit/`
- **Integration Test Reports**: `test-reports/integration/`
- **E2E Test Reports**: `test-reports/e2e/`
- **Performance Test Reports**: `test-reports/performance/`
- **Security Test Reports**: `test-reports/security/`
- **Coverage Reports**: `test-reports/coverage/`

### Report Formats

- **JUnit XML**: For CI/CD integration
- **HTML Coverage**: Interactive coverage reports
- **Performance Benchmarks**: Benchmark results and comparisons
- **Security Scan Reports**: Vulnerability findings

## CI/CD Integration

### GitHub Actions

The test suite is integrated with GitHub Actions for automated testing:

- **Lint & Format Check**: Ensures code quality
- **Unit Tests**: Runs on every push/PR
- **Integration Tests**: Runs on every push/PR
- **E2E Tests**: Runs on every push/PR
- **Performance Tests**: Runs on main/develop branches
- **Security Tests**: Runs on main/develop branches
- **Coverage Reports**: Generated for main branch

### Test Matrix

The CI/CD pipeline supports:
- Multiple Go versions
- Multiple database versions
- Multiple operating systems
- Parallel test execution
- Caching for faster builds

## Best Practices

### Writing Tests

1. **Arrange-Act-Assert Pattern**: Clear test structure
2. **Descriptive Test Names**: Use descriptive test names
3. **Test Isolation**: Each test should be independent
4. **Mock External Dependencies**: Use mocks for external services
5. **Error Testing**: Test both success and failure scenarios
6. **Edge Cases**: Test boundary conditions and edge cases
7. **Performance Considerations**: Avoid slow tests in unit tests

### Test Data Management

1. **Use Test Data Factory**: Centralized test data creation
2. **Cleanup After Tests**: Remove test data after execution
3. **Use Transactions**: For database tests, use transactions
4. **Random Data**: Use random data for uniqueness
5. **Realistic Data**: Use realistic test data

### Performance Testing

1. **Baseline Metrics**: Establish performance baselines
2. **Threshold Testing**: Define performance thresholds
3. **Load Testing**: Test under realistic load conditions
4. **Monitoring**: Monitor resource usage
5. **Regression Testing**: Catch performance regressions

### Security Testing

1. **OWASP Guidelines**: Follow OWASP testing guidelines
2. **Common Vulnerabilities**: Test for common security issues
3. **Input Validation**: Validate all inputs
4. **Authentication**: Test authentication mechanisms
5. **Authorization**: Test authorization controls
6. **Data Protection**: Test data encryption and protection

## Troubleshooting

### Common Issues

1. **Database Connection Issues**: Check Docker container status
2. **Test Dependencies**: Ensure all dependencies are installed
3. **Port Conflicts**: Check for port conflicts with existing services
4. **Permission Issues**: Ensure proper file permissions
5. **Memory Issues**: Monitor memory usage during performance tests

### Debug Mode

```bash
# Run tests with verbose output
go test -v -ldflags="-w -s" ./...

# Run tests with debug logging
TEST_LOG_LEVEL=debug go test -v ./...

# Run tests with race detection
go test -v -race ./...

# Run tests with specific timeout
go test -v -timeout=60s ./...
```

## Contributing

### Adding New Tests

1. **Follow Test Structure**: Place tests in appropriate directories
2. **Use Test Utilities**: Leverage existing test utilities
3. **Update Documentation**: Update test documentation
4. **Add CI/CD**: Ensure tests run in CI/CD pipeline
5. **Code Review**: Get tests reviewed before merging

### Test Maintenance

1. **Regular Updates**: Keep tests updated with code changes
2. **Refactor Tests**: Refactor tests alongside code refactoring
3. **Remove Deprecated Tests**: Remove tests for deprecated features
4. **Add New Test Cases**: Add test cases for new features
5. **Performance Monitoring**: Monitor test performance over time

## Conclusion

This comprehensive test suite ensures the Device Maintenance System is reliable, secure, and performant. By following this testing strategy, we can maintain high code quality and deliver a robust system that meets user requirements.

For questions or issues with the test suite, please contact the development team or open an issue in the project repository.