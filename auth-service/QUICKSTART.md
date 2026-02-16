# Quick Start Guide

This guide will help you get the OAuth server up and running quickly.

## Prerequisites

- Go 1.22.4+
- PostgreSQL 14+
- Git

## Step 1: Set Up PostgreSQL

### Option A: Using Docker (Recommended)
```bash
docker-compose up -d postgres
```

### Option B: Local PostgreSQL
```bash
# Create database
psql -U postgres
CREATE DATABASE auth_service;
\q
```

## Step 2: Configure Environment

```bash
# Copy environment template
cp .env.example .env

# Edit .env and update these critical values:
# - JWT_SECRET (use a strong random value)
# - DB_PASSWORD (your PostgreSQL password)
```

## Step 3: Install Dependencies

```bash
go mod download
```

## Step 4: Run the Server

```bash
# Using go run
go run cmd/server/main.go

# Or using make
make run

# Or build and run
make build
./bin/auth-server
```

The server will start on `http://localhost:8080`

## Step 5: Test the API

### Health Check
```bash
curl http://localhost:8080/health
```

### Register a User
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "username": "testuser",
    "password": "SecurePass123!",
    "first_name": "Test",
    "last_name": "User"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "SecurePass123!"
  }'
```

Save the `access_token` from the response.

### Get Profile
```bash
curl http://localhost:8080/api/v1/auth/profile \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

## Using Docker Compose (Full Stack)

```bash
# Start both PostgreSQL and auth service
docker-compose up -d

# View logs
docker-compose logs -f auth-service

# Stop services
docker-compose down
```

## Next Steps

1. **Create OAuth Clients**: You'll need to create OAuth clients programmatically or via database
2. **Implement Client Management**: Add endpoints for managing OAuth clients
3. **Add Rate Limiting**: Implement rate limiting for production use
4. **Enable HTTPS**: Use a reverse proxy (nginx, Caddy) with SSL certificates
5. **Set Up Monitoring**: Add logging, metrics, and health checks

## Troubleshooting

### Database Connection Issues
- Verify PostgreSQL is running: `pg_isready`
- Check connection details in `.env`
- Ensure database exists: `psql -U postgres -l`

### Port Already in Use
- Change `PORT` in `.env` to a different value
- Kill process using port 8080: `lsof -ti:8080 | xargs kill -9`

### Module Import Errors
```bash
go mod tidy
go mod download
```

## Development Tips

### Hot Reload (Optional)
Install Air for hot reload during development:
```bash
go install github.com/cosmtrek/air@latest
air
```

### Database Migrations
Migrations run automatically on server start. To reset:
```bash
# Drop and recreate database
psql -U postgres
DROP DATABASE auth_service;
CREATE DATABASE auth_service;
\q

# Restart server to run migrations
go run cmd/server/main.go
```

### Testing with Postman
Import the API endpoints into Postman or use the examples in README.md

## Production Deployment

See README.md for production deployment best practices including:
- HTTPS configuration
- Secret management
- Database backups
- Monitoring and logging
- Rate limiting
- Load balancing
