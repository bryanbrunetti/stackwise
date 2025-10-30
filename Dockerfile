# Multi-stage Dockerfile for Stackwise Go Application

# Stage 1: Build stage
FROM golang:1.23-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags='-w -s -extldflags "-static"' \
    -a -installsuffix cgo \
    -o stackwise \
    ./cmd/main.go

# Stage 2: Development stage
FROM alpine:latest AS development

# Install runtime dependencies
RUN apk --no-cache add ca-certificates tzdata curl wget

# Create app user
RUN addgroup -g 1001 -S stackwise && \
    adduser -u 1001 -S stackwise -G stackwise

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/stackwise .

# Copy static files and templates
COPY --chown=stackwise:stackwise web/ ./web/
COPY --chown=stackwise:stackwise migrations/ ./migrations/

# Create necessary directories
RUN mkdir -p uploads logs && \
    chown -R stackwise:stackwise /app

# Switch to non-root user
USER stackwise

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run the application
CMD ["./stackwise"]

# Stage 3: Production stage
FROM alpine:latest AS production

# Install runtime dependencies and security updates
RUN apk --no-cache add --update ca-certificates tzdata curl wget && \
    apk upgrade --available && \
    rm -rf /var/cache/apk/*

# Create app user with specific UID/GID for consistency
RUN addgroup -g 1001 -S stackwise && \
    adduser -u 1001 -S stackwise -G stackwise -h /app

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder --chown=stackwise:stackwise /app/stackwise .

# Copy static files and templates with proper ownership
COPY --from=builder --chown=stackwise:stackwise /app/web/ ./web/
COPY --from=builder --chown=stackwise:stackwise /app/migrations/ ./migrations/

# Create necessary directories with proper permissions
RUN mkdir -p uploads logs tmp && \
    chown -R stackwise:stackwise /app && \
    chmod -R 755 /app && \
    chmod 750 uploads logs tmp

# Switch to non-root user
USER stackwise

# Set environment variables
ENV GIN_MODE=release
ENV PORT=8080
ENV APP_ENV=production

# Expose port
EXPOSE 8080

# Add labels for better container management
LABEL maintainer="Stackwise Team"
LABEL version="1.0.0"
LABEL description="Stackwise - Rank Choice Forms Application"
LABEL org.opencontainers.image.title="Stackwise"
LABEL org.opencontainers.image.description="A web application for creating and managing rank choice forms"
LABEL org.opencontainers.image.version="1.0.0"
LABEL org.opencontainers.image.source="https://github.com/stackwise/stackwise"
LABEL org.opencontainers.image.licenses="MIT"

# Health check with more comprehensive testing
HEALTHCHECK --interval=30s --timeout=10s --start-period=40s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run the application
CMD ["./stackwise"]

# Stage 4: Debug stage (for troubleshooting)
FROM golang:1.23-alpine AS debug

# Install debugging tools
RUN apk add --no-cache git ca-certificates tzdata curl wget htop procps

# Install delve debugger
RUN go install github.com/go-delve/delve/cmd/dlv@latest

# Set working directory
WORKDIR /app

# Copy source code
COPY . .

# Build with debug symbols
RUN go build -gcflags="all=-N -l" -o stackwise-debug ./cmd/main.go

# Create app user
RUN addgroup -g 1001 -S stackwise && \
    adduser -u 1001 -S stackwise -G stackwise

# Change ownership
RUN chown -R stackwise:stackwise /app

# Switch to non-root user
USER stackwise

# Expose ports (app + delve)
EXPOSE 8080 40000

# Run with delve for debugging
CMD ["dlv", "--listen=:40000", "--headless=true", "--api-version=2", "--accept-multiclient", "exec", "./stackwise-debug"]
