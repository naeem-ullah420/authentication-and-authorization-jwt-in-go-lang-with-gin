# Go JWT Authentication API

A robust authentication system built with Go, Gin, GORM, PostgreSQL, Redis, and JWT.

## Features

- **User Registration & Login**: Secure password hashing with bcrypt.
- **JWT Authentication**: Access and Refresh token flow with rotation.
- **Token Versioning**: Invalidate all active sessions on password reset.
- **Password Reset**: Email-based password reset flow using MailHog for development.
- **Token Blacklisting**: Logout functionality using Redis to blacklist tokens.
- **Dockerized**: Easy setup with Docker and Docker Compose (including live-reloading for dev).
- **Environment Configuration**: Managed via `.env` file.

## Tech Stack

- **Framework**: [Gin](https://github.com/gin-gonic/gin)
- **ORM**: [GORM](https://gorm.io/)
- **Database**: PostgreSQL
- **Cache/Blacklist**: Redis
- **Email Testing**: MailHog
- **Live Reload**: [Air](https://github.com/air-verse/air)

## Project Setup

### Prerequisites

- Go 1.25+
- Docker & Docker Compose
- Postman or any API client

### 1. Clone the repository
```bash
git clone <repository-url>
cd jwt-auth
```

### 2. Environment Variables
Create a `.env` file in the root directory (or use the provided defaults):
```env
SERVER_PORT=8083
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=jwt_db
REDIS_HOST=localhost
REDIS_PORT=6379
JWT_SECRET=your_secret_key
MAIL_FROM=admin@example.com
MAIL_SMTP_HOST=localhost
MAIL_SMTP_PORT=1025
```

### 3. Running with Docker (Recommended)

#### Development (with Live Reload)
```bash
docker-compose -f docker-compose.dev.yaml up --build
```
The app will be available at `http://localhost:8083`.

#### Production-like
```bash
docker-compose up --build
```

### 4. Running Locally
Ensure PostgreSQL and Redis are running, then:
```bash
go run main.go
```

## API Documentation

All endpoints are prefixed with `/api/auth`.

### Public Endpoints

#### Register
- **URL**: `/register`
- **Method**: `POST`
- **Body**:
```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "password123"
}
```

#### Login
- **URL**: `/login`
- **Method**: `POST`
- **Body**:
```json
{
  "email": "john@example.com",
  "password": "password123"
}
```
- **Response**: Returns `access_token` and `refresh_token`.

#### Forgot Password
- **URL**: `/forgot-password`
- **Method**: `POST`
- **Body**: `{"email": "john@example.com"}`

#### Reset Password
- **URL**: `/reset-password?token=<reset_token>`
- **Method**: `POST`
- **Body**:
```json
{
  "password": "newpassword123",
  "confirm_password": "newpassword123"
}
```

### Protected Endpoints
*Requires `Authorization: Bearer <access_token>` header.*

#### Get User Data
- **URL**: `/get-user-data`
- **Method**: `GET`

#### Logout
- **URL**: `/logout`
- **Method**: `POST`
- **Description**: Blacklists the current access token in Redis.

### Token Management

#### Refresh Token
- **URL**: `/refresh`
- **Method**: `POST`
- **Header**: `Authorization: Bearer <refresh_token>`
- **Description**: Issues a new access token and a new refresh token (rotation).

## Development Tools

- **Adminer (DB Management)**: `http://localhost:8082`
- **MailHog (Email UI)**: `http://localhost:8025`
