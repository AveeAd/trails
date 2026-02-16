# OAuth 2.0 Auth Server

A production-ready OAuth 2.0 authorization server built with Go, Fiber framework, and JWT authentication.

## 🌉 New to Go? (From Express/Node.js)

If you are coming from a MERN/Express background, we've created a special guide just for you!
Check out [EXPRESS_TO_GO.md](./EXPRESS_TO_GO.md) to see how this project's structure and concepts map to what you already know.

## 🌟 Features

- **OAuth 2.0 Flows**
  - Authorization Code Grant (with PKCE support)
  - Client Credentials Grant
  - Resource Owner Password Credentials Grant
  - Refresh Token Grant
- **User Management**
  - Registration with password hashing (bcrypt)
  - Login with JWT token pair generation
  - Profile retrieval for authenticated users
- **Security**
  - PKCE support for public clients
  - Secure random token generation
  - JWT validation middleware
  - CORS and Request Logging
- **Infrastructure**
  - PostgreSQL database with GORM ORM
  - Auto-migrations for schema management
  - Clean Architecture (Handler-Service-Repository)
  - Docker & Docker Compose support
  - Makefile for common tasks
  - Swagger/OpenAPI documentation

## 🛠️ Technology Stack

- **Go 1.26.0**: Modern, high-performance language.
- **Fiber v2**: Express-inspired web framework for Go.
- **GORM**: Powerful developer-friendly ORM.
- **PostgreSQL**: Reliable relational database.
- **JWT**: Industry-standard token-based authentication.
- **Docker**: Containerization for consistent environments.
- **Swagger**: Interactive API documentation.

## 🚀 Quick Start

### 1. Prerequisites
- Docker & Docker Compose
- Go 1.26.0+ (if running locally)

### 2. Setup Environment
```bash
cp .env.example .env
# Edit .env with your specific secrets
```

### 3. Run with Docker (Recommended)
```bash
docker compose up -d
```
The server will be available at `http://localhost:8080`.

### 4. Run Locally
```bash
make deps    # Install dependencies
make run     # Build and run the service
```

## 📚 Documentation

- [QUICKSTART.md](./QUICKSTART.md): Step-by-step setup guide.
- [API.md](./API.md): Detailed API endpoint documentation.
- [PROJECT_OVERVIEW.md](./PROJECT_OVERVIEW.md): Architecture and technical overview.
- [EXPRESS_TO_GO.md](./EXPRESS_TO_GO.md): Guide for Node.js developers.
- **Swagger UI**: Visit `http://localhost:8080/swagger/index.html` when the server is running.

## 🏗️ Project Structure

```
.
├── cmd/
│   └── server/          # Main entry point
├── docs/                # Generated Swagger documentation
├── internal/
│   ├── config/          # Configuration loading
│   ├── database/        # DB connection & migrations
│   ├── handler/         # HTTP request handlers (Controllers)
│   ├── middleware/      # Custom middleware (Auth, Log, etc.)
│   ├── models/          # Data structures (Models/Schemas)
│   ├── repository/      # Data access layer (DB queries)
│   ├── service/         # Business logic layer
│   └── server/          # Fiber app setup & routing
├── Makefile             # Build & development scripts
├── Dockerfile           # Production build
└── docker-compose.yml   # Multi-container orchestration
```

## 🔐 Security Note

Always change the `JWT_SECRET` and database credentials in production. Ensure that your clients use TLS (HTTPS) when interacting with the server to protect sensitive tokens.

## 📝 License

This project is licensed under the MIT License.
