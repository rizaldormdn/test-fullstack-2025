# 🚀 Test Fullstack 2025

Unified Go application featuring **Factorial Calculator** and **Redis Authentication System** built with **Fiber** framework.

## 📋 Table of Contents
- [Features](#-features)
- [Prerequisites](#-prerequisites)
- [Installation & Setup](#-installation--setup)
- [Running the Application](#-running-the-application)
- [API Documentation](#-api-documentation)
- [Testing](#-testing)
- [Project Structure](#-project-structure)
- [Environment Variables](#-environment-variables)

## ✨ Features

### 🧮 Factorial Calculator
- Calculate `f(n) = ceil(n! / 2^n)` with efficient algorithm
- Support for negative number validation
- RESTful API endpoints
- Comprehensive test suite

### 🔐 Authentication System
- User registration and login
- JWT token-based authentication
- Password hashing with bcrypt
- Redis data storage
- Protected routes with middleware

## 📦 Prerequisites

Before running this application, make sure you have:

- [Go 1.21+](https://golang.org/dl/) installed
- [Docker](https://www.docker.com/get-started) installed
- [Docker Compose](https://docs.docker.com/compose/install/) installed
- [Git](https://git-scm.com/) installed

## 🔧 Installation & Setup

### 1. Clone the Repository
```bash
git clone https://github.com/rizaldormdn/test-fullstack-2025.git
cd test-fullstack-2025
```

### 2. Install Go Dependencies
```bash
go mod download
```

### 3. Setup Redis with Docker
```bash
# Start Redis container
docker-compose up -d

# Verify Redis is running
docker-compose ps

# Test Redis connection
docker exec -it redis-test redis-cli ping
# Should return: PONG
```

### 4. Environment Variables (Optional)
Create `.env` file in root directory:
```bash
REDIS_URL=localhost:6379
REDIS_PASSWORD=
JWT_SECRET=your-super-secret-jwt-key
PORT=3000
APP_MODE=both
```

## 🚀 Running the Application

### Mode 1: Factorial Calculator Only
```bash
go run main.go factorial
```
**Output:**
- Runs factorial calculator demo
- Shows calculation examples
- Tests error handling

### Mode 2: Authentication Server Only
```bash
go run main.go login
# or
go run main.go auth
```
**Output:**
- Starts Fiber web server on port 3000
- Redis authentication system
- JWT-based API endpoints

### Mode 3: Unified Server (Recommended)
```bash
go run main.go server
# or
go run main.go
# or
go run main.go both
```
**Output:**
- Runs both factorial and auth systems
- Complete REST API server
- All endpoints available

### Expected Server Output:
```
🚀 Starting Unified Web Server (Factorial + Auth)
✅ Connected to Redis successfully
✅ Test data seeded successfully
Test credentials: username=testuser, password=password123
🚀 Server starting on port 3000
📚 Available Services:
  🧮 Factorial Calculator:
    GET  /api/v1/factorial/calculate/:n
    GET  /api/v1/factorial/test
  🔐 Authentication:
    POST /api/v1/auth/register
    POST /api/v1/auth/login
    GET  /api/v1/auth/profile (protected)
    GET  /api/v1/auth/users/:username (protected)
  🔧 Common:
    GET  /api/v1/health
    GET  / - API documentation
```

## 📖 API Documentation

### 🧮 Factorial Calculator

#### Calculate Factorial Division
```bash
GET /api/v1/factorial/calculate/:n
```

**Example:**
```bash
curl http://localhost:3000/api/v1/factorial/calculate/6

# Response:
{
  "success": true,
  "data": {
    "input": 6,
    "result": 12,
    "formula": "ceil(n! / 2^n)"
  }
}
```

#### Run Test Suite
```bash
GET /api/v1/factorial/test
```

### 🔐 Authentication System

#### Register New User
```bash
POST /api/v1/auth/register
Content-Type: application/json

{
  "username": "aldo",
  "realname": "Aldo",
  "email": "aldo@gmail.com",
  "password": "aldo123"
}
```

#### User Login
```bash
POST /api/v1/auth/login
Content-Type: application/json

{
  "username": "aldo",
  "password": "aldo123"
}

# Response:
{
  "success": true,
  "message": "Login successful",
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "realname": "Aldo",
    "email": "aldo@gmail.com"
  }
}
```

#### Get User Profile (Protected)
```bash
GET /api/v1/auth/profile
Authorization: Bearer <jwt-token>
```

#### Get User by Username (Protected)
```bash
GET /api/v1/auth/users/:username
Authorization: Bearer <jwt-token>
```

### 🔧 Common Endpoints

#### Health Check
```bash
GET /api/v1/health
```

#### API Documentation
```bash
GET /
```

## 🧪 Testing

### Manual Testing with cURL

#### 1. Test Factorial Calculator
```bash
# Calculate f(6)
curl http://localhost:3000/api/v1/factorial/calculate/6

# Run test suite
curl http://localhost:3000/api/v1/factorial/test

# Test error handling
curl http://localhost:3000/api/v1/factorial/calculate/-1
```

#### 2. Test Authentication Flow
```bash
# Register new user
curl -X POST http://localhost:3000/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser2","realname":"Test User 2","email":"test2@example.com","password":"password123"}'

# Login user
curl -X POST http://localhost:3000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser2","password":"password123"}'

# Use the JWT token from login response for protected routes
export JWT_TOKEN="<token-from-login-response>"

curl -X GET http://localhost:3000/api/v1/auth/profile \
  -H "Authorization: Bearer $JWT_TOKEN"
```

### Testing with Postman/Thunder Client

Import this collection to Postman:

**Base URL:** `http://localhost:3000`

**Requests:**
1. **GET** `/api/v1/factorial/calculate/6`
2. **POST** `/api/v1/auth/register` (JSON body)
3. **POST** `/api/v1/auth/login` (JSON body)
4. **GET** `/api/v1/auth/profile` (with Bearer token)

## 📁 Project Structure

```
test-fullstack-2025/
├── auth/                    # Authentication module
│   ├── service.go          # Auth business logic
│   ├── handlers.go         # HTTP handlers
│   └── middleware.go       # JWT middleware
├── factorial/               # Factorial calculator module
│   └── factorial.go        # Factorial calculation logic
├── main.go                 # Main application entry point
├── go.mod                  # Go module dependencies
├── go.sum                  # Go dependency checksums
├── docker-compose.yml      # Redis container setup
└── README.md              # This file
```

## ⚙️ Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `APP_MODE` | Application mode (`factorial`\|`login`\|`both`) | `both` |
| `REDIS_URL` | Redis connection URL | `localhost:6379` |
| `REDIS_PASSWORD` | Redis password | empty |
| `JWT_SECRET` | JWT signing secret | auto-generated |
| `PORT` | Server port | `3000` |

## 🐳 Docker Commands

```bash
# Start Redis
docker-compose up -d

# View logs
docker-compose logs redis

# Stop Redis
docker-compose down

# Restart Redis
docker-compose restart

# Connect to Redis CLI
docker exec -it redis-test redis-cli
```

## 🎯 Quick Start Commands

```bash
# Clone and setup
git clone https://github.com/rizaldormdn/test-fullstack-2025.git
cd test-fullstack-2025
go mod download

# Start Redis
docker-compose up -d

# Run application
go run main.go server

# Test endpoints
curl http://localhost:3000/
curl http://localhost:3000/api/v1/factorial/calculate/6
```

**🚀 Happy Coding!**