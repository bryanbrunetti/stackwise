#!/bin/bash

# Stackwise Application Validation Script
# Tests all endpoints and functionality

set -e

echo "🧪 Stackwise Application Validation"
echo "=================================="

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_test() {
    echo -e "${BLUE}[TEST]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[PASS]${NC} $1"
}

print_fail() {
    echo -e "${RED}[FAIL]${NC} $1"
}

print_info() {
    echo -e "${YELLOW}[INFO]${NC} $1"
}

# Configuration
BASE_URL="http://localhost:8080"
TIMEOUT=10

# Test counter
TESTS_PASSED=0
TESTS_FAILED=0
TOTAL_TESTS=0

# Function to run HTTP test
run_test() {
    local name="$1"
    local url="$2"
    local expected_status="$3"
    local method="${4:-GET}"

    TOTAL_TESTS=$((TOTAL_TESTS + 1))
    print_test "$name"

    local response_code=$(curl -s -o /dev/null -w "%{http_code}" -X "$method" --connect-timeout $TIMEOUT "$url" 2>/dev/null)

    if [ "$response_code" = "$expected_status" ]; then
        print_success "$name - HTTP $response_code"
        TESTS_PASSED=$((TESTS_PASSED + 1))
    else
        print_fail "$name - Expected HTTP $expected_status, got HTTP $response_code"
        TESTS_FAILED=$((TESTS_FAILED + 1))
    fi
}

# Function to test JSON endpoint
test_json_endpoint() {
    local name="$1"
    local url="$2"
    local expected_field="$3"

    TOTAL_TESTS=$((TOTAL_TESTS + 1))
    print_test "$name"

    local response=$(curl -s --connect-timeout $TIMEOUT "$url" 2>/dev/null)

    if echo "$response" | grep -q "\"$expected_field\""; then
        print_success "$name - Contains expected field: $expected_field"
        TESTS_PASSED=$((TESTS_PASSED + 1))
    else
        print_fail "$name - Missing expected field: $expected_field"
        TESTS_FAILED=$((TESTS_FAILED + 1))
    fi
}

# Check if application is running
print_info "Checking if Stackwise application is running..."

if ! curl -s --connect-timeout 5 "$BASE_URL/health" >/dev/null 2>&1; then
    print_fail "Application is not running at $BASE_URL"
    print_info "Please start the application first:"
    print_info "  docker-compose up -d"
    print_info "  OR ./start.sh"
    exit 1
fi

print_success "Application is running!"
echo ""

# Test 1: Health Check
echo "🏥 Health Check Tests"
echo "===================="
test_json_endpoint "Health endpoint" "$BASE_URL/health" "status"
echo ""

# Test 2: Main Application Pages
echo "🌐 Main Application Tests"
echo "========================="
run_test "Homepage" "$BASE_URL/" "200"
run_test "Homepage redirect" "$BASE_URL" "301"
echo ""

# Test 3: Admin Panel
echo "🔧 Admin Panel Tests"
echo "===================="
run_test "Admin dashboard" "$BASE_URL/admin/" "200"
run_test "Admin redirect" "$BASE_URL/admin" "301"
run_test "Create form page" "$BASE_URL/admin/forms/create" "200"
echo ""

# Test 4: Static Assets
echo "📁 Static Assets Tests"
echo "======================"
run_test "CSS file" "$BASE_URL/static/css/style.css" "200"
run_test "JavaScript file" "$BASE_URL/static/js/app.js" "200"
echo ""

# Test 5: Sample Form (should exist from migration)
echo "📝 Sample Form Tests"
echo "===================="
run_test "Sample form view" "$BASE_URL/forms/1" "200"
run_test "Sample form results" "$BASE_URL/forms/1/results" "200"
echo ""

# Test 6: API Endpoints
echo "🔌 API Endpoint Tests"
echo "====================="
test_json_endpoint "Form stats API" "$BASE_URL/api/forms/1/stats" "form_id"
test_json_endpoint "Form choices API" "$BASE_URL/api/forms/1/choices" "High-Level"
echo ""

# Test 7: Error Handling
echo "❌ Error Handling Tests"
echo "======================="
run_test "Non-existent form" "$BASE_URL/forms/99999" "404"
run_test "Non-existent API endpoint" "$BASE_URL/api/forms/99999/stats" "404"
echo ""

# Test 8: Database Connection
echo "🗄️  Database Tests"
echo "=================="
print_test "Database connectivity"

# Try to get form data - if we get valid JSON, database is working
DB_TEST=$(curl -s "$BASE_URL/api/forms/1/stats" 2>/dev/null)
if echo "$DB_TEST" | grep -q "form_id"; then
    print_success "Database connectivity - Data retrieved successfully"
    TESTS_PASSED=$((TESTS_PASSED + 1))
else
    print_fail "Database connectivity - Unable to retrieve data"
    TESTS_FAILED=$((TESTS_FAILED + 1))
fi
TOTAL_TESTS=$((TOTAL_TESTS + 1))
echo ""

# Test 9: Docker Services
echo "🐳 Docker Services Tests"
echo "========================"
print_test "Docker services status"

if command -v docker-compose >/dev/null 2>&1; then
    # Check if services are running
    POSTGRES_STATUS=$(docker-compose ps postgres 2>/dev/null | grep "Up" || echo "Not running")
    REDIS_STATUS=$(docker-compose ps redis 2>/dev/null | grep "Up" || echo "Not running")
    APP_STATUS=$(docker-compose ps app 2>/dev/null | grep "Up" || echo "Not running")

    if echo "$POSTGRES_STATUS" | grep -q "Up"; then
        print_success "PostgreSQL service - Running"
        TESTS_PASSED=$((TESTS_PASSED + 1))
    else
        print_fail "PostgreSQL service - Not running"
        TESTS_FAILED=$((TESTS_FAILED + 1))
    fi

    if echo "$REDIS_STATUS" | grep -q "Up"; then
        print_success "Redis service - Running"
        TESTS_PASSED=$((TESTS_PASSED + 1))
    else
        print_fail "Redis service - Not running"
        TESTS_FAILED=$((TESTS_FAILED + 1))
    fi

    if echo "$APP_STATUS" | grep -q "Up"; then
        print_success "Stackwise app service - Running"
        TESTS_PASSED=$((TESTS_PASSED + 1))
    else
        print_fail "Stackwise app service - Not running"
        TESTS_FAILED=$((TESTS_FAILED + 1))
    fi

    TOTAL_TESTS=$((TOTAL_TESTS + 3))
else
    print_info "Docker Compose not available - Skipping service checks"
fi
echo ""

# Summary
echo "📊 Validation Summary"
echo "===================="
echo "Total Tests: $TOTAL_TESTS"
echo "Passed: $TESTS_PASSED"
echo "Failed: $TESTS_FAILED"

if [ $TESTS_FAILED -eq 0 ]; then
    echo ""
    print_success "🎉 All tests passed! Stackwise is working correctly."
    echo ""
    echo "🌐 Application URLs:"
    echo "   • Main App:    $BASE_URL"
    echo "   • Admin Panel: $BASE_URL/admin"
    echo "   • Sample Form: $BASE_URL/forms/1"
    echo "   • API Health:  $BASE_URL/health"
    echo ""
    echo "🚀 Ready to create your first rank choice form!"
    echo "   1. Go to $BASE_URL/admin"
    echo "   2. Click 'Create New Form'"
    echo "   3. Upload a CSV with your choices"
    echo "   4. Share the form link"
    exit 0
else
    echo ""
    print_fail "❌ $TESTS_FAILED test(s) failed. Please check the application."
    echo ""
    echo "🛠️  Troubleshooting:"
    echo "   • Check if all services are running: docker-compose ps"
    echo "   • View application logs: docker-compose logs app"
    echo "   • Restart services: docker-compose restart"
    echo ""
    exit 1
fi
