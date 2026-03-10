# Keyword Rank Tracker

A comprehensive SEO monitoring system built with Go (backend) and React (frontend) that tracks keyword rankings across Google, Bing, and Yahoo search engines.

## Features

- **User Authentication**: JWT-based auth with separate admin login
- **Keyword Management**: Add, edit, delete keywords with target positions
- **Multi-Engine Tracking**: Monitor rankings on Google, Bing, and Yahoo
- **Daily Automated Checks**: Configurable frequency with rate limiting
- **Historical Data**: Keep ranking history forever
- **Visual Dashboard**: Charts showing ranking trends over time
- **JST Timezone**: All times in Japan Standard Time
- **Reports**: Export to PDF and Excel (placeholder)
- **Admin Dashboard**: Manage all users and keywords

## Tech Stack

**Backend:**
- Go 1.21+ with Gin framework
- PostgreSQL for data storage
- Redis for caching and job queue
- JWT authentication
- Playwright for browser automation
- Daily cron job scheduler

**Frontend:**
- React 18 with TypeScript
- Vite for build tooling
- Material-UI (MUI) for components
- Recharts for data visualization
- Axios for API calls

**Infrastructure:**
- Docker & Docker Compose
- PostgreSQL 15
- Redis 7

## Quick Start

### Prerequisites

- Docker and Docker Compose
- Go 1.21+ (for local development)
- Node.js 20+ (for local development)

### Setup

1. **Clone and navigate to the project:**
```bash
cd keyword-rank-tracker
```

2. **Set up environment variables:**
```bash
cp .env.example .env
# Edit .env with your credentials
```

3. **Start all services:**
```bash
make up
```

This will start:
- PostgreSQL on port 5432
- Redis on port 6379
- Backend API on port 8080
- Frontend on port 3000
- Background worker for scraping

4. **Run database migrations:**
```bash
docker-compose exec backend-api psql -U krt_user -d keywordtracker -f migrations/001_initial.sql
```

5. **Access the application:**
- Frontend: http://localhost:3000
- Backend API: http://localhost:8080

### Default Admin

- Email: `admin@example.com`
- Password: `admin123` (change this in production!)

## Project Structure

```
keyword-rank-tracker/
├── docker-compose.yml          # Docker services configuration
├── Makefile                    # Common commands
├── .env.example               # Environment variables template
├── backend/
│   ├── cmd/
│   │   ├── api/              # Main API server entry
│   │   └── worker/           # Background job worker
│   ├── internal/
│   │   ├── domain/           # Business entities
│   │   ├── repository/       # Database access layer
│   │   ├── service/          # Business logic
│   │   ├── handler/          # HTTP handlers
│   │   ├── middleware/       # Auth, CORS, etc.
│   │   ├── job/              # Scheduled jobs
│   │   └── scraper/          # Search engine scrapers
│   ├── migrations/           # SQL migrations
│   └── Dockerfile
└── frontend/
    ├── src/
    │   ├── components/       # Reusable components
    │   ├── pages/            # Page components
    │   ├── hooks/            # Custom React hooks
    │   ├── api/              # API client
    │   └── types/            # TypeScript types
    └── Dockerfile
```

## API Endpoints

### Authentication
- `POST /api/auth/register` - Register new user
- `POST /api/auth/login` - User login
- `POST /api/auth/admin/login` - Admin login

### Keywords
- `GET /api/keywords` - List user's keywords
- `POST /api/keywords` - Create new keyword
- `GET /api/keywords/:id` - Get keyword details
- `PUT /api/keywords/:id` - Update keyword
- `DELETE /api/keywords/:id` - Delete keyword
- `GET /api/keywords/:id/rankings` - Get ranking history

## Configuration

### Environment Variables

**Required:**
- `DATABASE_URL` - PostgreSQL connection string
- `REDIS_URL` - Redis connection string
- `JWT_SECRET` - JWT signing secret
- `JWT_ADMIN_SECRET` - Admin JWT signing secret

**Optional:**
- `GOOGLE_ADS_*` - Google Ads API credentials (for search volume)
- `STRIPE_*` - Stripe API keys (for payments)
- `SENDGRID_API_KEY` - SendGrid API key (for email notifications)

## Development

### Running locally without Docker

**Backend:**
```bash
cd backend
go mod download
go run cmd/api/main.go
```

**Frontend:**
```bash
cd frontend
npm install
npm run dev
```

**Worker:**
```bash
cd backend
go run cmd/worker/main.go
```

### Running tests

**Backend:**
```bash
cd backend
go test ./...
```

**Frontend:**
```bash
cd frontend
npm test
```

### Database Migrations

Create new migration:
```bash
migrate create -ext sql -dir backend/migrations -seq migration_name
```

Apply migrations:
```bash
make migrate-up
```

Rollback:
```bash
make migrate-down
```

## Architecture

### Data Flow

1. User adds keyword via frontend
2. API stores keyword in PostgreSQL
3. Daily at 3:00 AM JST, worker fetches all active keywords
4. Worker scrapes each search engine with 5-second delays
5. Rankings stored in database
6. User views charts and reports in dashboard

### Rate Limiting

- 5 seconds between requests to same search engine
- 3 retry attempts on failure
- Respects robots.txt (should be configured in production)

### Security

- JWT tokens expire after 7 days (users) / 1 day (admin)
- Passwords hashed with bcrypt
- CORS configured for frontend
- SQL injection protection via sqlx

## Future Enhancements

- [ ] Google Ads API integration for search volumes
- [ ] PDF/Excel report generation
- [ ] Stripe payment integration
- [ ] Email notifications for ranking changes
- [ ] Geographic ranking checks
- [ ] Competitor tracking
- [ ] API rate limiting
- [ ] Playwright proxy rotation

## License

MIT License - feel free to use this project for your own purposes.

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## Support

For support, email support@example.com or open an issue in the repository.