#!/bin/bash

# Stackwise Development Startup Script
set -e

echo "🚀 Starting Stackwise Development Environment"
echo "============================================="

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if Docker is installed and running
check_docker() {
    if ! command -v docker &> /dev/null; then
        print_error "Docker is not installed. Please install Docker first."
        exit 1
    fi

    if ! docker info &> /dev/null; then
        print_error "Docker is not running. Please start Docker first."
        exit 1
    fi

    print_success "Docker is available and running"
}

# Check if Docker Compose is available
check_docker_compose() {
    if ! command -v docker-compose &> /dev/null; then
        print_error "Docker Compose is not installed. Please install Docker Compose first."
        exit 1
    fi
    print_success "Docker Compose is available"
}

# Create .env file if it doesn't exist
setup_env() {
    if [ ! -f .env ]; then
        print_status "Creating .env file from .env.example..."
        cp .env.example .env
        print_success ".env file created"
    else
        print_status ".env file already exists"
    fi
}

# Create necessary directories
setup_directories() {
    print_status "Creating necessary directories..."
    mkdir -p uploads logs
    chmod 755 uploads logs
    print_success "Directories created"
}

# Start services
start_services() {
    print_status "Starting PostgreSQL database..."
    docker-compose up -d postgres

    print_status "Waiting for database to be ready..."
    sleep 10

    # Check if database is ready
    for i in {1..30}; do
        if docker-compose exec -T postgres pg_isready -U stackwise -d stackwise &> /dev/null; then
            print_success "Database is ready"
            break
        fi
        if [ $i -eq 30 ]; then
            print_error "Database failed to start within 30 seconds"
            exit 1
        fi
        sleep 1
        echo -n "."
    done

    print_status "Starting Redis cache..."
    docker-compose up -d redis

    print_status "Building and starting Stackwise application..."
    docker-compose up -d --build app
}

# Show status
show_status() {
    echo ""
    print_success "✅ Stackwise is now running!"
    echo ""
    echo "🌐 Application URLs:"
    echo "   • Main App:    http://localhost:8080"
    echo "   • Admin Panel: http://localhost:8080/admin"
    echo "   • API Health:  http://localhost:8080/health"
    echo ""
    echo "🗄️  Database Connection:"
    echo "   • Host: localhost"
    echo "   • Port: 5432"
    echo "   • Database: stackwise"
    echo "   • User: stackwise"
    echo "   • Password: stackwise"
    echo ""
    echo "📊 Monitoring:"
    echo "   • View logs: docker-compose logs -f app"
    echo "   • View all services: docker-compose ps"
    echo "   • Stop services: docker-compose down"
    echo ""
}

# Show logs
show_logs() {
    print_status "Showing application logs (Ctrl+C to exit)..."
    docker-compose logs -f app
}

# Main execution
main() {
    case "${1:-start}" in
        "start")
            check_docker
            check_docker_compose
            setup_env
            setup_directories
            start_services
            show_status
            ;;
        "logs")
            show_logs
            ;;
        "stop")
            print_status "Stopping Stackwise services..."
            docker-compose down
            print_success "Services stopped"
            ;;
        "restart")
            print_status "Restarting Stackwise services..."
            docker-compose restart
            print_success "Services restarted"
            ;;
        "rebuild")
            print_status "Rebuilding and restarting Stackwise..."
            docker-compose down
            docker-compose up -d --build
            show_status
            ;;
        "status")
            docker-compose ps
            ;;
        "clean")
            print_warning "This will remove all containers, volumes, and images. Are you sure? (y/N)"
            read -r response
            if [[ "$response" =~ ^[Yy]$ ]]; then
                docker-compose down -v --remove-orphans
                docker system prune -f
                print_success "Cleanup completed"
            else
                print_status "Cleanup cancelled"
            fi
            ;;
        "help"|"-h"|"--help")
            echo "Stackwise Development Script"
            echo ""
            echo "Usage: $0 [command]"
            echo ""
            echo "Commands:"
            echo "  start     Start all services (default)"
            echo "  stop      Stop all services"
            echo "  restart   Restart all services"
            echo "  rebuild   Rebuild and restart services"
            echo "  logs      Show application logs"
            echo "  status    Show service status"
            echo "  clean     Remove all containers and volumes"
            echo "  help      Show this help message"
            echo ""
            ;;
        *)
            print_error "Unknown command: $1"
            print_status "Use '$0 help' to see available commands"
            exit 1
            ;;
    esac
}

# Run main function with all arguments
main "$@"
