# Go Workout Tracker

A workout tracking REST API built in Go as a learning exercise to understand Go fundamentals and web development patterns.

## Features

- RESTful API for workout management
- PostgreSQL database integration with migrations
- Clean architecture with separated concerns
- HTTP routing with chi router
- Structured logging

## Tech Stack

- **Language:** Go
- **Database:** PostgreSQL
- **Router:** go-chi/chi
- **Migrations:** pressly/goose
- **Database Driver:** jackc/pgx

## Project Structure

```
├── cmd/                    # Application entry points
├── internal/
│   ├── api/               # HTTP handlers
│   ├── app/               # Application setup and configuration
│   ├── routes/            # Route definitions
│   └── store/             # Database layer
├── migrations/            # Database migrations
└── docker-compose.yml     # PostgreSQL setup
```

## Getting Started

### Prerequisites

- Go 1.19+
- Docker & Docker Compose

### Setup

1. **Start the database:**
   ```bash
   docker-compose up -d
   ```

2. **Run the application:**
   ```bash
   go run main.go
   ```

   Or with custom port:
   ```bash
   go run main.go -port 3000
   ```

### API Endpoints

- `GET /health` - Health check
- `GET /workout/{id}` - Get workout by ID
- `POST /workout` - Create new workout

### Example Usage

```bash
# Health check
curl http://localhost:8080/health

# Get workout by ID
curl http://localhost:8080/workout/123

# Create workout
curl -X POST http://localhost:8080/workout
```

## Learning Goals

This project explores:
- Go syntax and idioms
- HTTP server setup and routing
- Database integration and migrations
- Error handling patterns
- Package organization and dependency injection
- Clean architecture principles

## Database

The application uses PostgreSQL with automated migrations. The database schema includes:
- Users
- Workouts
- Workout entries

Migrations are managed using goose and run automatically on application startup.