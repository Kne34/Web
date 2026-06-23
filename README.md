# TPA Web — Go Microservices Backend

A microservices-based backend built with Go and Gin, featuring JWT authentication and file upload management.

## Architecture

```
Client
  └── API Gateway (:8080)
        ├── /auth/*    →  Auth Service (:8081)   [public]
        ├── /upload/*  →  Upload Service (:8082)  [protected]
        └── /chat/*    →  Chat Service            [protected, not yet implemented]
```

The API Gateway validates JWT access tokens and injects `X-User-ID` into proxied requests. Downstream services trust this header for user identity.

Each service follows a layered architecture:

```
Controller → Service → Repository → Database
    ↑ DTOs               ↑ Models
```

## Services

### API Gateway (`Backend/api-gateway`)
- Reverse proxy built with Gin
- Validates `Authorization: Bearer <token>` on protected routes
- Forwards `X-User-ID` header to upstream services

### Auth Service (`Backend/auth-service`)
Handles user registration, login, and token lifecycle.

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/auth/register` | No | Create a new account |
| POST | `/auth/login` | No | Login, returns access token + sets refresh cookie |
| POST | `/auth/refresh` | Cookie | Issue a new access token |
| POST | `/auth/logout` | Cookie | Invalidate refresh token |
| GET | `/auth/profile` | Bearer | Get current user profile |

### Upload Service (`Backend/upload-service`)
Manages file uploads scoped to the authenticated user.

| Method | Path | Description |
|--------|------|-------------|
| POST | `/upload/files` | Upload a file (multipart/form-data, field: `file`) |
| GET | `/upload/files` | List all files owned by the user |
| GET | `/upload/files/:id` | Download a file by ID |
| DELETE | `/upload/files/:id` | Delete a file by ID |

## Getting Started

### Prerequisites
- [Docker](https://www.docker.com/) and Docker Compose
- [Go 1.21+](https://go.dev/) (for local development)

### Run with Docker Compose

```bash
cd Backend
docker-compose up --build
```

This starts two PostgreSQL instances, the auth-service, and the upload-service.

| Service | URL |
|---------|-----|
| Auth Service | http://localhost:8081 |
| Upload Service | http://localhost:8082 |
| Auth DB (PostgreSQL) | localhost:5433 |
| Upload DB (PostgreSQL) | localhost:5434 |

### Run Locally

Copy `.env.example` to `.env` inside each service directory, fill in the values, then run:

```bash
cd Backend/auth-service && go run main.go
cd Backend/upload-service && go run main.go
cd Backend/api-gateway && go run main.go
```

## Environment Variables

Each service has a `.env.example` file. Copy it to `.env` and update the values.

### Auth Service
```env
DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=your-db-password
DB_NAME=authdb
DB_PORT=5432
ACCESS_TOKEN_SECRET=your-access-token-secret
REFRESH_TOKEN_SECRET=your-refresh-token-secret
PORT=8081
ENV=development
```

### Upload Service
```env
DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=your-db-password
DB_NAME=uploaddb
DB_PORT=5432
ACCESS_TOKEN_SECRET=your-access-token-secret
REFRESH_TOKEN_SECRET=your-refresh-token-secret
PORT=8082
```

### API Gateway
```env
PORT=8080
AUTH_SERVICE_URL=http://localhost:8081
UPLOAD_SERVICE_URL=http://localhost:8082
CHAT_SERVICE_URL=http://localhost:8083
ACCESS_TOKEN_SECRET=your-access-token-secret
```

> `ACCESS_TOKEN_SECRET` must be the same value across all services.

## Project Structure

```
Web/
├── Backend/
│   ├── docker-compose.yml
│   ├── api-gateway/
│   │   └── main.go
│   ├── auth-service/
│   │   ├── controllers/    # HTTP binding & response
│   │   ├── dtos/           # Request & response structs
│   │   ├── services/       # Business logic
│   │   ├── repository/     # GORM queries
│   │   ├── models/         # User, RefreshToken
│   │   ├── middleware/     # JWT validation
│   │   ├── config/
│   │   ├── database/
│   │   ├── Dockerfile
│   │   └── main.go
│   └── upload-service/
│       ├── controllers/    # HTTP binding & response
│       ├── dtos/           # Request & response structs
│       ├── services/       # Business logic
│       ├── repository/     # GORM queries
│       ├── models/         # File
│       ├── config/
│       ├── database/
│       ├── Dockerfile
│       └── main.go
└── Frontend/               # Not yet implemented
```

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Language | Go |
| Framework | Gin |
| Database | PostgreSQL |
| ORM | GORM |
| Auth | JWT (golang-jwt/jwt v5) + bcrypt |
| Config | godotenv |
| Container | Docker / Docker Compose |
