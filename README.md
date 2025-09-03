# Authentication Template (Go + Gin)

This project is a simple authentication template built with Go and the Gin web framework. It provides a basic structure for user authentication, including registration, login, JWT-based authentication, and user management.

## Features

- User registration and login
- JWT authentication middleware
- RESTful API structure
- Environment variable support
- Graceful server shutdown

## Packages Used

- [Gin](https://github.com/gin-gonic/gin): HTTP web framework
- [GORM](https://gorm.io/): ORM for database operations
- [godotenv](https://github.com/joho/godotenv): Loads environment variables from `.env` files
- [jwt-go](https://github.com/golang-jwt/jwt): JWT authentication

## Project Structure

```
main.go                  # Entry point
controllers/             # Request handlers
helpers/                 # Helper functions (auth, token)
initializers/            # DB and environment setup
middleware/              # Auth middleware
models/                  # Database models
routes/                  # API route definitions
```

## Getting Started

1. **Clone the repository**

   ```bash
   git clone <repo-url>
   cd authuntication_template
   ```

2. **Set up environment variables**
   - Create a `.env` file in the root directory with your configuration (DB connection, JWT secret, etc).
   - Refer to the .env.example file for guidance.
3. **Install dependencies**

   ```bash
   go mod tidy
   ```

4. **Run the application**

   ```bash
   go run main.go
   ```

   The server will start on the port specified in your `.env` file (default: 3000).

## API Endpoints

- `POST /api/auth/register` — Register a new user
- `POST /api/auth/login` — Login and receive JWT
- `GET /api/user/profile` — Get user profile (protected)
- `GET /healthz` — Health check
