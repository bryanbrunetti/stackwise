#!/bin/bash

# Find Available Ports Script for Stackwise Docker Compose
# This script helps you find available ports and configure your environment

echo "🔍 Stackwise Port Finder"
echo "========================"

# Function to check if a port is available
check_port() {
    local port=$1
    if command -v nc >/dev/null 2>&1; then
        # Use netcat if available
        nc -z localhost $port 2>/dev/null
        return $?
    elif command -v lsof >/dev/null 2>&1; then
        # Use lsof if available
        lsof -i :$port >/dev/null 2>&1
        return $?
    else
        # Fallback: try to bind to the port
        (echo >/dev/tcp/localhost/$port) 2>/dev/null
        return $?
    fi
}

# Function to find next available port starting from a given port
find_available_port() {
    local start_port=$1
    local port=$start_port

    while [ $port -le 65535 ]; do
        if ! check_port $port; then
            echo $port
            return 0
        fi
        port=$((port + 1))
    done

    echo "No available port found starting from $start_port" >&2
    return 1
}

# Function to suggest port configuration
suggest_ports() {
    echo "🚀 Suggested available ports:"
    echo "----------------------------"

    # Find available app port (starting from 8080)
    app_port=$(find_available_port 8080)
    if [ $? -eq 0 ]; then
        echo "APP_PORT=$app_port"
    else
        app_port=$(find_available_port 3000)
        if [ $? -eq 0 ]; then
            echo "APP_PORT=$app_port"
        else
            echo "APP_PORT=8000  # Please verify this port is available"
        fi
    fi

    # Find available PostgreSQL port (starting from 5432)
    pg_port=$(find_available_port 5432)
    if [ $? -eq 0 ]; then
        echo "POSTGRES_PORT=$pg_port"
    else
        echo "POSTGRES_PORT=5433  # Please verify this port is available"
    fi

    # Find available Redis port (starting from 6379)
    redis_port=$(find_available_port 6379)
    if [ $? -eq 0 ]; then
        echo "REDIS_PORT=$redis_port"
    else
        echo "REDIS_PORT=6380  # Please verify this port is available"
    fi

    # HTTP/HTTPS ports (usually need to be 80/443 or high numbers)
    http_port=$(find_available_port 8000)
    if [ $? -eq 0 ]; then
        echo "HTTP_PORT=$http_port"
    else
        echo "HTTP_PORT=8001  # Please verify this port is available"
    fi

    https_port=$(find_available_port 8443)
    if [ $? -eq 0 ]; then
        echo "HTTPS_PORT=$https_port"
    else
        echo "HTTPS_PORT=8444  # Please verify this port is available"
    fi
}

# Function to create .env file with suggested ports
create_env_file() {
    local env_file=".env"
    local backup_file=".env.backup.$(date +%s)"

    # Backup existing .env if it exists
    if [ -f "$env_file" ]; then
        echo "📁 Backing up existing .env to $backup_file"
        cp "$env_file" "$backup_file"
    fi

    echo "📝 Creating new .env file with available ports..."

    # Get suggested ports
    app_port=$(find_available_port 8080)
    [ $? -ne 0 ] && app_port=8000

    pg_port=$(find_available_port 5432)
    [ $? -ne 0 ] && pg_port=5433

    redis_port=$(find_available_port 6379)
    [ $? -ne 0 ] && redis_port=6380

    http_port=$(find_available_port 8000)
    [ $? -ne 0 ] && http_port=8001

    https_port=$(find_available_port 8443)
    [ $? -ne 0 ] && https_port=8444

    # Create .env file
    cat > "$env_file" << EOF
# Stackwise Docker Compose Port Configuration
# Generated on $(date)

# Main application port (access your app at http://localhost:$app_port)
APP_PORT=$app_port

# Database port
POSTGRES_PORT=$pg_port

# Redis cache port
REDIS_PORT=$redis_port

# Nginx ports (only used with production profile)
HTTP_PORT=$http_port
HTTPS_PORT=$https_port

# Add your other environment variables below this line
EOF

    echo "✅ Created $env_file with available ports"
    echo "🌐 Your app will be available at: http://localhost:$app_port"
}

# Function to show current port usage
show_port_status() {
    echo "📊 Current port status:"
    echo "----------------------"

    ports=(8080 5432 6379 80 443 3000 8000 9000)

    for port in "${ports[@]}"; do
        if check_port $port; then
            echo "Port $port: ❌ IN USE"
        else
            echo "Port $port: ✅ Available"
        fi
    done
}

# Main script logic
case "${1:-help}" in
    "suggest"|"find")
        suggest_ports
        ;;
    "create"|"setup")
        create_env_file
        ;;
    "status"|"check")
        show_port_status
        ;;
    "help"|*)
        echo "Usage: $0 [command]"
        echo ""
        echo "Commands:"
        echo "  suggest    Show suggested available ports"
        echo "  create     Create .env file with available ports"
        echo "  status     Show current port usage status"
        echo "  help       Show this help message"
        echo ""
        echo "Examples:"
        echo "  $0 suggest          # Show available ports"
        echo "  $0 create           # Create .env with available ports"
        echo "  $0 status           # Check which ports are in use"
        echo ""
        echo "After running 'create', start your services with:"
        echo "  docker-compose up -d"
        ;;
esac
