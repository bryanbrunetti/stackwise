# Stackwise - Rank Choice Forms Application

![Stackwise Logo](https://via.placeholder.com/400x100/667eea/ffffff?text=Stackwise)

A modern, user-friendly web application for creating and managing rank choice forms. Built with Go, Gin framework, PostgreSQL, and Docker.

[![Go Version](https://img.shields.io/badge/Go-1.23+-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Docker](https://img.shields.io/badge/Docker-Ready-blue.svg)](https://docker.com)

## Features

### 🎯 Core Features
- **Easy Form Creation** - Create ranking forms with intuitive web interface
- **CSV Import** - Upload choices via CSV files (Name, Group, Description)
- **Drag & Drop Ranking** - Interactive drag-and-drop interface for users
- **Group Organization** - Organize choices into logical groups
- **Top X Limiting** - Limit users to rank only their top X choices
- **Real-time Results** - Beautiful charts and statistics
- **Responsive Design** - Works on desktop, tablet, and mobile

### 📊 Analytics & Visualization
- Total votes and response tracking
- Average ranking calculations
- Distribution charts showing rank spread
- Real-time results updates
- Export capabilities

### 🔧 Technical Features
- **Containerized** - Full Docker support with Docker Compose
- **Database Migrations** - Automated database schema management
- **RESTful API** - Clean API endpoints for integration
- **Admin Panel** - Comprehensive administrative interface
- **Security** - SQL injection protection, input validation
- **Performance** - Optimized queries and caching

## Quick Start

### Prerequisites
- Docker and Docker Compose
- OR Go 1.23+ and PostgreSQL 12+

### Option 1: Docker Compose (Recommended)

1. **Clone the repository**
   ```bash
   git clone https://github.com/yourusername/stackwise.git
   cd stackwise
   ```

2. **Start the application**
   ```bash
   docker-compose up -d
   ```

3. **Access the application**
   - Main app: http://localhost:8080
   - Admin panel: http://localhost:8080/admin
   - Database: localhost:5432

### Option 2: Local Development

1. **Clone and setup**
   ```bash
   git clone https://github.com/yourusername/stackwise.git
   cd stackwise
   cp .env.example .env
   ```

2. **Start PostgreSQL**
   ```bash
   docker run --name stackwise-postgres -e POSTGRES_DB=stackwise -e POSTGRES_USER=stackwise -e POSTGRES_PASSWORD=stackwise -p 5432:5432 -d postgres:15
   ```

3. **Install dependencies and run**
   ```bash
   go mod download
   go run cmd/main.go
   ```

## Usage Guide

### Creating Your First Form

1. **Navigate to Admin Panel**
   - Go to http://localhost:8080/admin
   - Click "Create New Form"

2. **Configure Form Settings**
   ```
   Title: "Favorite Programming Languages"
   Description: "Rank your favorite programming languages"
   Top X: 5 (optional - limit to top 5 choices)
   ```

3. **Upload Choices via CSV**
   Create a CSV file with your choices:
   ```csv
   Choice Name,Group,Description
   Python,High-level,Easy to learn and powerful
   JavaScript,Web,Essential for web development
   Go,Systems,Fast compilation and execution
   Rust,Systems,Memory safety without garbage collection
   Java,Enterprise,Popular for large applications
   ```

4. **Share Your Form**
   - Copy the form link from the admin panel
   - Share with your audience
   - Monitor results in real-time

### CSV Format

Your CSV file should have three columns:

| Column | Required | Description |
|--------|----------|-------------|
| Choice Name | ✅ Yes | The name of the choice to be ranked |
| Group | ❌ No | Category/group for organizing choices |
| Description | ❌ No | Additional details about the choice |

**Example CSV:**
```csv
Pizza,Food,Classic Italian dish with various toppings
Burger,Food,American sandwich with beef patty
Sushi,Food,Japanese rice and fish combination
Ice Cream,Dessert,Sweet frozen dairy treat
Chocolate,Dessert,Sweet confection from cocoa
```

## API Documentation

### Public Endpoints

#### Get Form Details
```http
GET /forms/{id}
```

#### Submit Form Response
```http
POST /forms/{id}/submit
Content-Type: application/json

{
  "user_id": "user123",
  "free_text": "Additional comments...",
  "rankings": [
    {"choice_id": 1, "rank": 1},
    {"choice_id": 3, "rank": 2},
    {"choice_id": 2, "rank": 3}
  ]
}
```

#### Get Form Results
```http
GET /forms/{id}/results
GET /api/forms/{id}/stats
```

### Admin Endpoints

#### Create Form
```http
POST /admin/forms/create
Content-Type: multipart/form-data

title=My Form
description=Form description
top_x=5
```

#### Upload CSV
```http
POST /admin/forms/{id}/upload-csv
Content-Type: multipart/form-data

csv_file=@choices.csv
```

#### Update Form
```http
POST /admin/forms/{id}/update
Content-Type: multipart/form-data

title=Updated Title
active=true
```

## Configuration

### Environment Variables

Create a `.env` file based on `.env.example`:

```env
# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=stackwise
DB_PASSWORD=stackwise
DB_NAME=stackwise

# Server
PORT=8080
GIN_MODE=release

# Security (generate random strings for production)
JWT_SECRET=your-super-secret-jwt-key-here
SESSION_SECRET=your-session-secret-key-here
```

### Docker Configuration

The `docker-compose.yml` includes:
- **PostgreSQL** - Primary database
- **Redis** - Caching (optional)
- **Nginx** - Reverse proxy for production
- **Application** - Main Stackwise service

## Development

### Project Structure
```
stackwise/
├── cmd/                    # Application entry points
│   └── main.go
├── internal/              # Private application code
│   ├── database/         # Database connection & migrations
│   ├── handlers/         # HTTP request handlers
│   ├── models/          # Data models
│   └── services/        # Business logic
├── web/                  # Frontend assets
│   ├── templates/       # HTML templates
│   └── static/         # CSS, JS, images
├── migrations/          # Database migrations
├── docker-compose.yml   # Docker services
├── Dockerfile          # Container definition
└── README.md           # This file
```

### Running Tests
```bash
go test ./...
```

### Building for Production
```bash
# Build binary
go build -o stackwise cmd/main.go

# Build Docker image
docker build -t stackwise:latest .
```

### Database Migrations

The application automatically runs migrations on startup. To create new migrations:

1. Add SQL files to the `migrations/` directory
2. Follow naming convention: `001_initial_schema.up.sql`
3. Include corresponding down migration: `001_initial_schema.down.sql`

## Deployment

### Production Checklist

- [ ] Set strong passwords in environment variables
- [ ] Enable HTTPS with SSL certificates
- [ ] Configure database backups
- [ ] Set up monitoring and logging
- [ ] Configure rate limiting
- [ ] Review security settings

### Docker Production Setup

1. **Update environment variables**
   ```bash
   cp .env.example .env.production
   # Edit .env.production with production values
   ```

2. **Deploy with production profile**
   ```bash
   docker-compose --env-file .env.production -f docker-compose.yml up -d
   ```

3. **Enable Nginx reverse proxy**
   ```bash
   docker-compose --profile production up -d
   ```

## Troubleshooting

### Common Issues

**Database Connection Failed**
```bash
# Check if PostgreSQL is running
docker-compose ps postgres

# View logs
docker-compose logs postgres
```

**Port Already in Use**
```bash
# Find what's using port 8080
lsof -i :8080

# Kill the process or change PORT in .env
```

**CSV Upload Issues**
- Ensure CSV is properly formatted with headers
- Check file encoding (UTF-8 recommended)
- Verify file size limits (default: 10MB)

**Permission Errors**
```bash
# Fix ownership
sudo chown -R $USER:$USER ./stackwise

# Fix permissions
chmod -R 755 ./stackwise
```

### Debug Mode

Run with debug logging:
```bash
# Set environment variable
export LOG_LEVEL=debug
go run cmd/main.go

# Or with Docker
docker-compose up --build
```

## Contributing

We welcome contributions! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

### Go Version Requirements

This project requires Go 1.23 or later. The application uses modern Go features and modules that are not available in earlier versions.

### Development Workflow

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/amazing-feature`
3. Make your changes and add tests
4. Commit: `git commit -m "Add amazing feature"`
5. Push: `git push origin feature/amazing-feature`
6. Open a Pull Request

### Code Style

- Follow Go conventions and best practices
- Use `gofmt` for formatting
- Add comments for exported functions
- Write tests for new features

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Support

- 📧 Email: support@stackwise.com
- 🐛 Issues: [GitHub Issues](https://github.com/yourusername/stackwise/issues)
- 💬 Discussions: [GitHub Discussions](https://github.com/yourusername/stackwise/discussions)
- 📚 Documentation: [Wiki](https://github.com/yourusername/stackwise/wiki)

## Acknowledgments

- Built with [Gin](https://github.com/gin-gonic/gin) - HTTP web framework
- [PostgreSQL](https://postgresql.org) - Database
- [Bootstrap](https://getbootstrap.com) - UI framework
- [Chart.js](https://chartjs.org) - Data visualization
- [SortableJS](https://sortablejs.github.io/Sortable/) - Drag & drop functionality

---

**Made with ❤️ by the Stackwise Team**