# Port Configuration Guide

This guide helps you resolve Docker network conflicts and configure custom ports for the Stackwise application.

## Quick Fix for Network Error

If you're seeing this error:
```
failed to create network stackwise_stackwise-network: Error response from daemon: invalid pool request: Pool overlaps with other one on this address space
```

The Docker Compose configuration has been updated to avoid network conflicts. Simply run:

```bash
docker-compose up -d
```

## Port Configuration

### Method 1: Automatic Port Detection (Recommended)

Use the provided script to automatically find available ports:

```bash
# Check which ports are currently in use
./find-ports.sh status

# Get suggestions for available ports
./find-ports.sh suggest

# Automatically create .env file with available ports
./find-ports.sh create
```

After running `./find-ports.sh create`, start your services:

```bash
docker-compose up -d
```

### Method 2: Manual Port Configuration

1. Copy the port configuration template:
   ```bash
   cp ports.env .env
   ```

2. Edit `.env` to use different ports if needed:
   ```bash
   # Example: Change app port from 8080 to 3000
   APP_PORT=3000
   POSTGRES_PORT=5432
   REDIS_PORT=6379
   HTTP_PORT=80
   HTTPS_PORT=443
   ```

3. Start your services:
   ```bash
   docker-compose up -d
   ```

### Method 3: One-time Port Override

You can also override ports directly when starting Docker Compose:

```bash
# Use port 3000 for the app instead of 8080
APP_PORT=3000 docker-compose up -d

# Use multiple custom ports
APP_PORT=3000 POSTGRES_PORT=5433 REDIS_PORT=6380 docker-compose up -d
```

## Default Ports

| Service    | Default Port | Environment Variable | Access URL                    |
|------------|--------------|---------------------|-------------------------------|
| App        | 8080         | `APP_PORT`          | http://localhost:8080         |
| PostgreSQL | 5432         | `POSTGRES_PORT`     | localhost:5432                |
| Redis      | 6379         | `REDIS_PORT`        | localhost:6379                |
| Nginx HTTP | 80           | `HTTP_PORT`         | http://localhost              |
| Nginx HTTPS| 443          | `HTTPS_PORT`        | https://localhost             |

## Common Alternative Ports

If the default ports are in use, try these alternatives:

- **App**: 3000, 8000, 9000, 4000
- **PostgreSQL**: 5433, 5434, 15432
- **Redis**: 6380, 6381, 16379
- **HTTP**: 8080, 8000, 3000
- **HTTPS**: 8443, 8444, 4443

## Troubleshooting

### Check if a port is in use:
```bash
# On macOS/Linux
lsof -i :8080

# Alternative method
netstat -tulpn | grep :8080
```

### Find processes using specific ports:
```bash
# Kill process on port 8080
lsof -ti:8080 | xargs kill -9
```

### Reset Docker networks:
```bash
# Stop all containers
docker-compose down

# Remove all Docker networks (careful!)
docker network prune

# Start services again
docker-compose up -d
```

## Production Considerations

When deploying to production:

1. Use standard ports (80/443) for web traffic
2. Keep database ports (5432/6379) internal or use non-standard ports for security
3. Consider using Docker secrets for sensitive environment variables
4. Use the `production` profile for Nginx:
   ```bash
   docker-compose --profile production up -d
   ```

## Environment File Priority

Docker Compose reads environment variables in this order:
1. Command line (`APP_PORT=3000 docker-compose up`)
2. `.env` file in the project directory
3. Default values in `docker-compose.yml` (e.g., `${APP_PORT:-8080}`)

This allows you to easily override ports without modifying the Docker Compose file.