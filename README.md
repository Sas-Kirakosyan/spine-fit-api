# Fitspine API

A fitness training platform backend for people who want to build a stronger, better-looking body naturally, while safely training around lower-back issues such as L5–S1 disc problems and sciatica.

## Features

- **User Authentication**: JWT-based authentication system
- **Back Issue Tracking**: Users can log their specific back issues and severity levels
- **Exercise Database**: Comprehensive exercise database with back-friendly filtering
- **Workout Plans**: Create and manage personalized workout plans
- **Safety Filters**: Automatically filter exercises based on user's back issues
- **Workout Sessions**: Track workout progress and history

## Tech Stack

- **Go 1.21+** - Programming language
- **Fiber v2** - Web framework
- **PostgreSQL** - Database
- **GORM** - ORM
- **JWT** - Authentication
- **Docker** - Containerization

## Quick Start

### Prerequisites

- Go 1.21 or higher
- Docker and Docker Compose
- Git

### Option 1: Using Docker (Recommended)

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd fitness-api
   ```

2. **Start the services**
   ```bash
   docker-compose up -d
   ```

3. **The API will be available at**
   - API: http://localhost:8080
   - pgAdmin: http://localhost:5050 (admin@fitspine.com / admin123)

### Option 2: Local Development

1. **Install PostgreSQL**
   - Install PostgreSQL on your system
   - Create a database named `fitspine_db`

2. **Set up environment variables**
   ```bash
   cp env.example .env
   # Edit .env with your database credentials
   ```

3. **Install dependencies**
   ```bash
   go mod download
   ```

4. **Run the application**
   ```bash
   go run cmd/server/main.go
   ```

## API Endpoints

### Authentication
- `POST /api/v1/auth/register` - User registration
- `POST /api/v1/auth/login` - User login

### User Management
- `GET /api/v1/user/profile` - Get user profile
- `PUT /api/v1/user/profile` - Update user profile
- `GET /api/v1/user/back-issues` - Get user's back issues
- `POST /api/v1/user/back-issues` - Add back issue
- `PUT /api/v1/user/back-issues/:id` - Update back issue
- `DELETE /api/v1/user/back-issues/:id` - Delete back issue

### Exercises
- `GET /api/v1/exercises` - Get all exercises (with filters)
- `GET /api/v1/exercises/:id` - Get specific exercise
- `GET /api/v1/exercises/back-friendly` - Get back-friendly exercises for user
- `GET /api/v1/exercises/categories` - Get exercise categories
- `GET /api/v1/exercises/muscle-groups` - Get muscle groups

### Workouts
- `GET /api/v1/workouts/plans` - Get user's workout plans
- `POST /api/v1/workouts/plans` - Create workout plan
- `GET /api/v1/workouts/plans/:id` - Get specific workout plan
- `POST /api/v1/workouts` - Create workout
- `POST /api/v1/workouts/:id/exercises` - Add exercise to workout
- `POST /api/v1/workouts/:id/start` - Start workout session
- `PUT /api/v1/workouts/sessions/:id/complete` - Complete workout session
- `GET /api/v1/workouts/history` - Get workout history

## Database Schema

### Core Models
- **User**: User profiles with back issue tracking
- **Exercise**: Exercise database with safety restrictions
- **WorkoutPlan**: User's workout plans
- **Workout**: Individual workouts within plans
- **WorkoutSession**: Tracked workout sessions

### Safety Features
- **BackIssue**: User's specific back problems
- **BackIssueRestriction**: Exercise restrictions based on back issues

## Development

### Project Structure
```
├── cmd/
│   └── server/
│       └── main.go          # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go        # Configuration management
│   ├── database/
│   │   └── database.go      # Database connection
│   ├── handlers/
│   │   ├── auth.go          # Authentication handlers
│   │   ├── user.go          # User management handlers
│   │   ├── exercise.go      # Exercise handlers
│   │   └── workout.go       # Workout handlers
│   ├── middleware/
│   │   ├── auth.go          # JWT authentication
│   │   ├── cors.go          # CORS middleware
│   │   └── logger.go        # Logging middleware
│   ├── models/
│   │   ├── user.go          # User models
│   │   ├── exercise.go      # Exercise models
│   │   └── workout.go       # Workout models
│   └── seed/
│       └── seed.go          # Database seeding
├── docker-compose.yml       # Docker services
├── Dockerfile              # Go application container
└── README.md               # This file
```

### Adding New Exercises

1. Add exercises to `internal/seed/seed.go`
2. Run the seeding function to populate the database
3. Add any necessary back issue restrictions

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `APP_PORT` | Server port | 8080 |
| `APP_ENV` | Environment (dev/prod) | dev |
| `DB_DSN` | Database connection string | Required |
| `JWT_SECRET` | JWT signing secret | Required |

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is licensed under the MIT License.
