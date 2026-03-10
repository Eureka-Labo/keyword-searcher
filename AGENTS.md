# Agentic Coding Guidelines

## Project Overview

Full-stack keyword rank tracking application with Go backend (Gin) and React frontend (Vite + TypeScript + Tailwind CSS).

## Build Commands

### Backend (Go)
```bash
# Build API server
cd backend && go build ./cmd/api/main.go

# Build specific command
cd backend && go build ./cmd/rank-checker/main.go
cd backend && go build ./cmd/worker/main.go

# Run development server
cd backend && go run ./cmd/api/main.go

# Database migrations
cd backend && go run cmd/migrate/main.go
```

### Frontend (TypeScript/React)
```bash
# Development server
cd frontend && npm run dev

# Production build
cd frontend && npm run build

# Preview production build
cd frontend && npm run preview
```

### Docker
```bash
# Start all services
make up

# View logs
make logs

# Stop services
make down

# Clean volumes
make clean
```

## Test Commands

### Go Backend
```bash
# Run all tests
cd backend && go test ./...

# Run specific package
cd backend && go test ./internal/service/...

# Run single test
cd backend && go test -run TestCreateTargetKeyword ./internal/service/

# Run with verbose output
cd backend && go test -v ./...

# Run with coverage
cd backend && go test -cover ./...
```

### Frontend (Vitest)
```bash
# Run all tests once
cd frontend && npm test

# Run in watch mode
cd frontend && npm test -- --watch

# Run specific test file
cd frontend && npm test -- TargetKeywords.test.tsx

# Run specific test by name
cd frontend && npm test -- -t "should create target keyword"

# Run with coverage
cd frontend && npm test -- --coverage
```

## Code Style Guidelines

### Go Backend

**Imports:**
- Standard library first
- Third-party packages second
- Internal packages last ("keyword-rank-tracker/...")
- Group with blank lines between sections

**Naming:**
- PascalCase for exported types/functions
- camelCase for unexported
- Use descriptive names: `CreateTargetKeyword` not `CreateTK`
- Interface names: `Service`, `Repository` (not `IService`)

**Types:**
- Use `uuid.UUID` from `github.com/google/uuid` for IDs
- Use `pq.StringArray` for PostgreSQL text arrays
- Use pointers for optional fields (`*time.Time`, `*int`)
- JSON tags: snake_case (`json:"target_keyword_id"`)
- DB tags: snake_case (`db:"target_keyword_id"`)

**Error Handling:**
- Always check errors: `if err != nil { return err }`
- Wrap errors with context: `fmt.Errorf("failed to create: %w", err)`
- Return early on errors (guard clauses)
- Use HTTP status codes appropriately in handlers

**Project Structure:**
- `domain/`: Models and business logic
- `handler/`: HTTP handlers (Gin)
- `service/`: Business logic layer
- `repository/`: Database operations
- `middleware/`: Auth, CORS, etc.
- `cmd/`: Application entry points

### Frontend (TypeScript/React)

**Imports:**
- React imports first
- Third-party libraries (grouped by source)
- Internal imports last with `@/` alias
- Order: React → Libraries → Components → Utils/Types

**Naming:**
- Components: PascalCase (`TargetKeywords`)
- Hooks: camelCase starting with `use`
- Interfaces: PascalCase (`TargetKeyword`)
- Constants: UPPER_SNAKE_CASE

**Types:**
- Always use explicit types (no implicit any)
- Define interfaces for API responses
- Use optional chaining: `keyword?.id`
- Nullable fields marked with `?:`

**Components:**
- Use functional components with hooks
- Props interface required
- Default exports for page components
- Named exports for utilities

**Styling:**
- Use Tailwind CSS utility classes
- Use shadcn/ui components from `@/components/ui/`
- Theme values over hardcoded colors
- Responsive design with Tailwind breakpoints

## Git Workflow

- Never commit directly to main
- Create feature branches: `git checkout -b feature/target-keywords`
- Write descriptive commit messages
- Run tests before committing

## Environment Variables

Backend requires:
- `DATABASE_URL`: PostgreSQL connection string
- `JWT_SECRET`: For token signing
- `DATAFORSEO_LOGIN` / `DATAFORSEO_PASSWORD`: For API access
- `APP_PORT`: Server port (default 8080)
- `STRIPE_SECRET_KEY`: For payment processing

Frontend requires:
- `VITE_API_URL`: Backend API URL (default: http://localhost:8080)

## Testing Philosophy

- Test business logic in service layer
- Mock external dependencies (DB, APIs)
- Handler tests check HTTP responses
- Frontend: Test user interactions and API integration
- Use table-driven tests in Go
