#!/bin/bash

# Test Runner Script for Device Maintenance System
# This script runs different types of tests and generates reports

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Test configuration
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TEST_REPORTS_DIR="${PROJECT_ROOT}/test-reports"
DOCKER_COMPOSE_FILE="${PROJECT_ROOT}/docker-compose.test.yml"

# Test types
TEST_TYPES=("unit" "integration" "e2e" "performance" "security")
DEFAULT_TEST_TYPES=("unit" "integration")

# Function to print colored output
print_status() {
    local color=$1
    local message=$2
    echo -e "${color}$(date '+%Y-%m-%d %H:%M:%S') - ${message}${NC}"
}

# Function to cleanup function
cleanup() {
    print_status $YELLOW "Cleaning up..."
    docker-compose -f "$DOCKER_COMPOSE_FILE" down -v --remove-orphans 2>/dev/null || true
    exit 1
}

# Function to setup test environment
setup_test_environment() {
    print_status $BLUE "Setting up test environment..."

    # Create test reports directory
    mkdir -p "$TEST_REPORTS_DIR"

    # Download dependencies
    print_status $BLUE "Downloading dependencies..."
    go mod download
    go mod tidy

    # Install test tools
    print_status $BLUE "Installing test tools..."
    go install github.com/golang/mock/mockgen@latest
    go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest

    # Generate mocks
    print_status $BLUE "Generating mocks..."
    if [ -d "$PROJECT_ROOT/mocks" ]; then
        find "$PROJECT_ROOT/mocks" -name "*.go" -delete
    fi
    go generate ./...
}

# Function to run unit tests
run_unit_tests() {
    print_status $GREEN "Running unit tests..."

    local unit_report_dir="${TEST_REPORTS_DIR}/unit"
    mkdir -p "$unit_report_dir"

    # Run unit tests with coverage
    if go test -v -race -coverprofile="${unit_report_dir}/coverage.out" -covermode=atomic ./tests/unit/... 2>&1 | tee "${unit_report_dir}/unit-test-output.txt"; then
        print_status $GREEN "Unit tests passed"

        # Generate HTML coverage report
        go tool cover -html="${unit_report_dir}/coverage.out" -o "${unit_report_dir}/coverage.html"

        # Generate coverage summary
        go tool cover -func="${unit_report_dir}/coverage.out" > "${unit_report_dir}/coverage-summary.txt"

        return 0
    else
        print_status $RED "Unit tests failed"
        return 1
    fi
}

# Function to run integration tests
run_integration_tests() {
    print_status $GREEN "Running integration tests..."

    local integration_report_dir="${TEST_REPORTS_DIR}/integration"
    mkdir -p "$integration_report_dir"

    # Start services
    print_status $BLUE "Starting test services..."
    docker-compose -f "$DOCKER_COMPOSE_FILE" up -d postgres redis

    # Wait for services to be ready
    print_status $BLUE "Waiting for services to be ready..."
    sleep 10

    # Run integration tests
    if INTEGRATION_TEST=true go test -v -p=1 ./tests/integration/... 2>&1 | tee "${integration_report_dir}/integration-test-output.txt"; then
        print_status $GREEN "Integration tests passed"
        return 0
    else
        print_status $RED "Integration tests failed"
        return 1
    fi
}

# Function to run E2E tests
run_e2e_tests() {
    print_status $GREEN "Running E2E tests..."

    local e2e_report_dir="${TEST_REPORTS_DIR}/e2e"
    mkdir -p "$e2e_report_dir"

    # Start all services
    print_status $BLUE "Starting all services for E2E tests..."
    docker-compose -f "$DOCKER_COMPOSE_FILE" up -d postgres redis

    # Wait for services to be ready
    print_status $BLUE "Waiting for services to be ready..."
    sleep 15

    # Run E2E tests
    if E2E_TEST=true go test -v -p=1 ./tests/e2e/... 2>&1 | tee "${e2e_report_dir}/e2e-test-output.txt"; then
        print_status $GREEN "E2E tests passed"
        return 0
    else
        print_status $RED "E2E tests failed"
        return 1
    fi
}

# Function to run performance tests
run_performance_tests() {
    print_status $GREEN "Running performance tests..."

    local perf_report_dir="${TEST_REPORTS_DIR}/performance"
    mkdir -p "$perf_report_dir"

    # Start services
    print_status $BLUE "Starting services for performance tests..."
    docker-compose -f "$DOCKER_COMPOSE_FILE" up -d postgres redis

    # Wait for services to be ready
    print_status $BLUE "Waiting for services to be ready..."
    sleep 10

    # Run performance tests
    if PERFORMANCE_TEST=true go test -v -bench=. -benchmem -benchtime=10s ./tests/performance/... 2>&1 | tee "${perf_report_dir}/performance-test-output.txt"; then
        print_status $GREEN "Performance tests completed"
        return 0
    else
        print_status $RED "Performance tests failed"
        return 1
    fi
}

# Function to run security tests
run_security_tests() {
    print_status $GREEN "Running security tests..."

    local security_report_dir="${TEST_REPORTS_DIR}/security"
    mkdir -p "$security_report_dir"

    # Start services
    print_status $BLUE "Starting services for security tests..."
    docker-compose -f "$DOCKER_COMPOSE_FILE" up -d postgres redis

    # Wait for services to be ready
    print_status $BLUE "Waiting for services to be ready..."
    sleep 10

    # Run security scan
    print_status $BLUE "Running security scan..."
    gosec -fmt=json -out="${security_report_dir}/gosec-report.json" ./...

    # Run security tests
    if SECURITY_TEST=true go test -v ./tests/security/... 2>&1 | tee "${security_report_dir}/security-test-output.txt"; then
        print_status $GREEN "Security tests passed"
        return 0
    else
        print_status $RED "Security tests failed"
        return 1
    fi
}

# Function to generate test report
generate_test_report() {
    print_status $BLUE "Generating test report..."

    local report_file="${TEST_REPORTS_DIR}/test-summary.md"

    cat > "$report_file" << EOF
# Test Summary Report

Generated on: $(date)

## Test Results

EOF

    # Add results for each test type
    for test_type in "${TEST_TYPES[@]}"; do
        local report_dir="${TEST_REPORTS_DIR}/${test_type}"
        local output_file="${report_dir}/${test_type}-test-output.txt"

        if [ -f "$output_file" ]; then
            echo "### ${test_type^} Tests" >> "$report_file"

            # Count passed and failed tests
            local passed=$(grep -c "PASS" "$output_file" 2>/dev/null || echo "0")
            local failed=$(grep -c "FAIL" "$output_file" 2>/dev/null || echo "0")

            echo "- **Passed**: $passed" >> "$report_file"
            echo "- **Failed**: $failed" >> "$report_file"
            echo "- **Output**: [${test_type}-test-output.txt](${test_type}/${test_type}-test-output.txt)" >> "$report_file"
            echo "" >> "$report_file"
        fi
    done

    # Add coverage information
    local coverage_file="${TEST_REPORTS_DIR}/unit/coverage-summary.txt"
    if [ -f "$coverage_file" ]; then
        echo "## Coverage Summary" >> "$report_file"
        echo "\`\`\`" >> "$report_file"
        cat "$coverage_file" >> "$report_file"
        echo "\`\`\`" >> "$report_file"
    fi

    print_status $GREEN "Test report generated: $report_file"
}

# Function to show usage
show_usage() {
    echo "Usage: $0 [OPTIONS] [TEST_TYPES...]"
    echo ""
    echo "Options:"
    echo "  -h, --help          Show this help message"
    echo "  -c, --cleanup       Cleanup test environment"
    echo "  -r, --report        Generate test report only"
    echo "  -a, --all          Run all test types"
    echo "  -v, --verbose      Verbose output"
    echo ""
    echo "Test Types:"
    echo "  unit               Run unit tests (default)"
    echo "  integration        Run integration tests (default)"
    echo "  e2e                Run end-to-end tests"
    echo "  performance        Run performance tests"
    echo "  security           Run security tests"
    echo ""
    echo "Examples:"
    echo "  $0                  Run default tests (unit + integration)"
    echo "  $0 -a               Run all tests"
    echo "  $0 unit e2e         Run unit and E2E tests"
    echo "  $0 --cleanup        Cleanup test environment"
}

# Main function
main() {
    local test_types=("${DEFAULT_TEST_TYPES[@]}")
    local cleanup_only=false
    local report_only=false
    local verbose=false

    # Parse command line arguments
    while [[ $# -gt 0 ]]; do
        case $1 in
            -h|--help)
                show_usage
                exit 0
                ;;
            -c|--cleanup)
                cleanup_only=true
                shift
                ;;
            -r|--report)
                report_only=true
                shift
                ;;
            -a|--all)
                test_types=("${TEST_TYPES[@]}")
                shift
                ;;
            -v|--verbose)
                verbose=true
                shift
                ;;
            -*)
                print_status $RED "Unknown option: $1"
                show_usage
                exit 1
                ;;
            *)
                # Check if it's a valid test type
                if [[ " ${TEST_TYPES[@]} " =~ " $1 " ]]; then
                    test_types=("$1")
                    shift
                    while [[ $# -gt 0 && ! "$1" =~ ^- ]]; do
                        if [[ " ${TEST_TYPES[@]} " =~ " $1 " ]]; then
                            test_types+=("$1")
                        else
                            print_status $RED "Invalid test type: $1"
                            show_usage
                            exit 1
                        fi
                        shift
                    done
                else
                    print_status $RED "Invalid test type: $1"
                    show_usage
                    exit 1
                fi
                ;;
        esac
    done

    # Set up signal handlers
    trap cleanup SIGINT SIGTERM

    # Change to project directory
    cd "$PROJECT_ROOT"

    # Handle cleanup only
    if [ "$cleanup_only" = true ]; then
        print_status $YELLOW "Cleaning up test environment..."
        docker-compose -f "$DOCKER_COMPOSE_FILE" down -v --remove-orphans 2>/dev/null || true
        rm -rf "$TEST_REPORTS_DIR" 2>/dev/null || true
        exit 0
    fi

    # Handle report only
    if [ "$report_only" = true ]; then
        generate_test_report
        exit 0
    fi

    # Setup test environment
    setup_test_environment

    # Run tests
    local failed_tests=0

    for test_type in "${test_types[@]}"; do
        print_status $BLUE "Running ${test_type} tests..."

        case $test_type in
            unit)
                run_unit_tests || ((failed_tests++))
                ;;
            integration)
                run_integration_tests || ((failed_tests++))
                ;;
            e2e)
                run_e2e_tests || ((failed_tests++))
                ;;
            performance)
                run_performance_tests || ((failed_tests++))
                ;;
            security)
                run_security_tests || ((failed_tests++))
                ;;
        esac

        # Cleanup after each test type
        docker-compose -f "$DOCKER_COMPOSE_FILE" down -v --remove-orphans 2>/dev/null || true
    done

    # Generate test report
    generate_test_report

    # Final status
    if [ $failed_tests -eq 0 ]; then
        print_status $GREEN "All tests passed successfully!"
        exit 0
    else
        print_status $RED "$failed_tests test type(s) failed"
        exit 1
    fi
}

# Run main function
main "$@"