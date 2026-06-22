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

This starts PostgreSQL and the auth-service. The auth service will be available at `http://localhost:8081`.

### Run Locally

Each service can be run independently. Copy the example env vars below into a `.env` file inside each service directory.

**Auth Service**
```bash
cd Backend/auth-service
# create .env (see Environment Variables below)
go run main.go
```

**Upload Service**
```bash
cd Backend/upload-service
# create .env
go run main.go
```

**API Gateway**
```bash
cd Backend/api-gateway
# create .env
go run main.go
```

## Environment Variables

### Auth Service (`Backend/auth-service/.env`)
```env
DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=authdb
DB_PORT=5432
ACCESS_TOKEN_SECRET=your-access-secret
REFRESH_TOKEN_SECRET=your-refresh-secret
PORT=8081
ENV=development
```

### Upload Service (`Backend/upload-service/.env`)
```env
DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=uploaddb
DB_PORT=5432
ACCESS_TOKEN_SECRET=your-access-secret
REFRESH_TOKEN_SECRET=your-refresh-secret
PORT=8082
```

### API Gateway (`Backend/api-gateway/.env`)
```env
AUTH_SERVICE_URL=http://localhost:8081
UPLOAD_SERVICE_URL=http://localhost:8082
CHAT_SERVICE_URL=http://localhost:8083
ACCESS_TOKEN_SECRET=your-access-secret
PORT=8080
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
│   │   ├── config/
│   │   ├── database/
│   │   ├── handlers/   # register, login, refresh, logout, profile
│   │   ├── middleware/ # JWT generation & validation
│   │   ├── models/     # User, RefreshToken
│   │   └── main.go
│   └── upload-service/
│       ├── config/
│       ├── database/
│       ├── handlers/   # upload, list, download, delete
│       ├── models/     # File
│       └── main.go
└── Frontend/           # Not yet implemented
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
