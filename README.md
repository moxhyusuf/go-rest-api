# Go REST API

REST API sederhana menggunakan `net/http` built-in Go tanpa framework eksternal.

## Requirement

- Go  >= 1.26.3

## Struktur Project

```
go-rest-api/
├── handlers/          # HTTP request handlers
│   └── user.go       # User endpoints
├── models/           # Data models
│   └── user.go       # User struct
├── middleware/       # Custom middleware
│   └── logger.go     # Logger dan CORS middleware
├── main.go           # Entry point
├── go.mod            # Module definition
└── README.md         # Documentation
```

## Menjalankan Aplikasi

### 1. Menjalankan Server
```bash
go run main.go
```

Server akan berjalan di `http://localhost:8080`

## API Endpoints

### Health Check
```bash
GET /health
```

**Response:**
```json
{
  "status": "OK"
}
```

### Users Management

#### Get All Users
```bash
GET /api/users
```

#### Get User by ID
```bash
GET /api/users/1
```

#### Create New User
```bash
POST /api/users
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com",
  "age": 30
}
```

#### Update User
```bash
PUT /api/users/1
Content-Type: application/json

{
  "name": "Jane Doe",
  "email": "jane@example.com",
  "age": 28
}
```

#### Delete User
```bash
DELETE /api/users/1
```

## Fitur

- REST API dengan endpoint CRUD
- JSON request/response
- Error handling
- Middleware Logger
- CORS support
- In-memory data storage (untuk demo)
- HTTP method routing menggunakan `net/http`

## Testing dengan cURL

```bash
# Get all users
curl http://localhost:8080/api/users

# Get user by ID
curl http://localhost:8080/api/users/1

# Create user
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","email":"alice@example.com","age":25}'

# Update user
curl -X PUT http://localhost:8080/api/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Bob","email":"bob@example.com","age":32}'

# Delete user
curl -X DELETE http://localhost:8080/api/users/1

# Health check
curl http://localhost:8080/health
```

## Build untuk Production

```bash
# Build binary
go build -o go-rest-api main.go

# Run binary
./go-rest-api
```