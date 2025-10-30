# Stackwise - Quick Start Guide

Get your rank choice forms application running in under 5 minutes! 🚀

## What is Stackwise?

Stackwise is a modern web application that allows you to:
- 📝 Create interactive ranking forms
- 📊 Upload choices via CSV files  
- 🎯 Let users drag-and-drop to rank preferences
- 📈 View real-time results with beautiful charts
- 👥 Manage everything through an admin panel

## Prerequisites

You need one of these setups:

**Option A: Docker (Recommended)**
- Docker & Docker Compose installed
- 5 minutes of your time

**Option B: Local Development**
- Go 1.23+
- PostgreSQL 12+
- 10 minutes of your time

## 🚀 Super Quick Start (Docker)

```bash
# 1. Clone the repository
git clone <your-repo-url>
cd stackwise

# 2. Start everything with one command
./start.sh

# 3. Open your browser
# Main app: http://localhost:8080
# Admin: http://localhost:8080/admin
```

That's it! Your application is running.

## 📖 Step-by-Step Guide

### 1. Start the Application

Using the startup script:
```bash
./start.sh start
```

Or using Docker Compose directly:
```bash
cp .env.example .env
docker-compose up -d
```

Or using Make:
```bash
make start
```

### 2. Create Your First Form

1. **Go to Admin Panel**: http://localhost:8080/admin
2. **Click "Create New Form"**
3. **Fill in the details**:
   ```
   Title: "Favorite Movies"
   Description: "Rank your all-time favorite movies"
   Top X: 5 (optional - limit to top 5 choices)
   ```
4. **Click "Create Form"**

### 3. Add Choices via CSV

Create a CSV file named `movies.csv`:
```csv
Choice Name,Group,Description
The Godfather,Drama,Classic crime family saga
Star Wars,Sci-Fi,Space opera that changed cinema
Pulp Fiction,Crime,Quentin Tarantino masterpiece
The Shawshank Redemption,Drama,Story of hope and friendship
Inception,Sci-Fi,Mind-bending thriller about dreams
Casablanca,Romance,Timeless wartime love story
The Dark Knight,Action,Batman's greatest challenge
Goodfellas,Crime,Rise and fall in the mob
```

Upload it in the form editor and watch your choices appear!

### 4. Share and Collect Rankings

1. **Copy the form link** from the admin panel
2. **Share it** with your audience
3. **Watch responses** come in real-time
4. **View beautiful charts** showing the results

## 🎯 Example Use Cases

### **Team Decision Making**
```csv
Option,Category,Description
Remote Work,Policy,Full remote work policy
Hybrid,Policy,3 days office 2 days home
Office First,Policy,Primarily office-based
```

### **Product Feature Prioritization**
```csv
Feature,Type,Impact
Dark Mode,UI,Improves user experience
Mobile App,Platform,Reaches mobile users
API Integration,Technical,Enables third-party connections
```

### **Event Planning**
```csv
Venue,Type,Details
Beach Resort,Outdoor,Ocean view with activities
Mountain Lodge,Indoor,Cozy atmosphere with fireplace
City Hotel,Urban,Central location with amenities
```

## 🔧 Development Commands

| Command | Description |
|---------|-------------|
| `./start.sh start` | Start all services |
| `./start.sh stop` | Stop all services |
| `./start.sh logs` | View application logs |
| `./start.sh status` | Check service status |
| `make build` | Build the Go application |
| `make test` | Run tests |
| `make clean` | Clean up build artifacts |

## 📋 What You Get

### **For Form Creators**
- ✅ Intuitive admin interface
- ✅ CSV bulk upload (Name, Group, Description)
- ✅ Real-time response monitoring
- ✅ Beautiful result visualizations
- ✅ Form sharing and management

### **For Form Users**
- ✅ Drag-and-drop ranking interface
- ✅ Mobile-responsive design
- ✅ Grouped choice organization
- ✅ Optional comment fields
- ✅ Immediate result viewing

### **For Developers**
- ✅ Modern Go + Gin framework
- ✅ PostgreSQL database
- ✅ Docker containerization
- ✅ RESTful API endpoints
- ✅ Comprehensive test suite

## 🌐 URLs After Startup

| Service | URL | Description |
|---------|-----|-------------|
| **Main App** | http://localhost:8080 | Public form interface |
| **Admin Panel** | http://localhost:8080/admin | Form management |
| **API Health** | http://localhost:8080/health | System status |
| **Database** | localhost:5432 | PostgreSQL (stackwise/stackwise) |

## 🛠️ Configuration

The application uses environment variables from `.env`:

```bash
# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=stackwise
DB_PASSWORD=stackwise
DB_NAME=stackwise

# Server
PORT=8080
```

## 📊 Sample Data

The application comes with a sample form "Favorite Programming Languages" with 8 choices across different categories. Perfect for testing the interface!

## 🆘 Troubleshooting

### Port 8080 Already in Use
```bash
# Check what's using the port
lsof -i :8080

# Change port in .env file
PORT=8081
```

### Database Connection Issues
```bash
# Restart database
docker-compose restart postgres

# Check database logs
docker-compose logs postgres
```

### Application Won't Start
```bash
# Check all services
docker-compose ps

# View application logs
docker-compose logs app

# Full restart
./start.sh restart
```

## 🎉 Next Steps

1. **Create your first form** using the admin panel
2. **Upload your CSV** with choices to rank
3. **Share the form link** with your audience
4. **Watch the results** come in real-time
5. **Explore the API** at `/api/forms/{id}/stats`

## 📚 Learn More

- **Full Documentation**: See `README.md`
- **API Reference**: Check the handlers for endpoint details
- **Database Schema**: Review `migrations/001_initial_schema.sql`
- **Frontend Code**: Explore `web/templates/` and `web/static/`

---

**Ready to rank? Let's go! 🏆**