# Event Booking Planner

A full-stack event booking application built with React, Golang, and Nx monorepo.

## Project Structure

```
├── apps/
│   ├── web/                    # React frontend (Vite + TypeScript)
│   │   ├── src/
│   │   │   ├── app/
│   │   │   │   ├── components/ # React components
│   │   │   │   ├── hooks/      # Custom hooks
│   │   │   │   ├── pages/      # Page components
│   │   │   │   └── services/   # API services
│   │   │   ├── styles/         # Global styles
│   │   │   └── types/          # TypeScript types
│   │   └── ...
│   │
│   └── api/                    # Golang backend
│       ├── cmd/server/         # Entry point
│       ├── internal/
│       │   ├── config/         # Configuration
│       │   ├── handlers/       # HTTP handlers
│       │   ├── middleware/     # HTTP middleware
│       │   ├── models/         # Data models
│       │   ├── repository/     # Database layer
│       │   ├── routes/         # Route definitions
│       │   └── services/       # Business logic
│       ├── pkg/                # Shared packages
│       └── migrations/         # Database migrations
│
├── docker-compose.yml          # Docker services
├── nx.json                     # Nx configuration
└── package.json                # NPM scripts
```

## Prerequisites

- Node.js 20+
- Go 1.22+
- Docker & Docker Compose
- PostgreSQL (or use Docker)

## Getting Started

### 1. Install Dependencies

```bash
# Install Node.js dependencies
npm install

# Install Go dependencies
cd apps/api && go mod download
```

### 2. Setup Environment

```bash
# Copy environment file
cp .env.example .env
```

### 3. Start Database

```bash
# Start PostgreSQL with Docker
docker-compose up db -d
```

### 4. Run Migrations

```bash
# Connect to database and run migrations
docker exec -i event-booking-planner-db-1 psql -U user -d eventdb < apps/api/migrations/001_initial.sql
```

### 5. Start Development Servers

```bash
# Start both frontend and backend
npm start

# Or start individually
npm run start:web   # Frontend on http://localhost:3000
npm run start:api   # Backend on http://localhost:8080
```

## Available Scripts

| Command | Description |
|---------|-------------|
| `npm start` | Start both web and API servers |
| `npm run start:web` | Start React frontend only |
| `npm run start:api` | Start Go backend only |
| `npm run build` | Build all applications |
| `npm run test` | Run all tests |
| `npm run lint` | Lint all applications |
| `npm run generate:types` | Generate TypeScript types from OpenAPI |

## Nx Commands

```bash
# Build specific project
npx nx build web
npx nx build api

# Run tests for specific project
npx nx test web
npx nx test api

# View dependency graph
npx nx graph

# Run affected commands (only changed projects)
npx nx affected:build
npx nx affected:test
```

## Docker

```bash
# Build and start all services
docker-compose up --build

# Start in detached mode
docker-compose up -d

# Stop all services
docker-compose down

# View logs
docker-compose logs -f
```

## API Endpoints

### Events

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/events` | Get all events |
| GET | `/api/events/:id` | Get event by ID |
| POST | `/api/events` | Create new event |
| PUT | `/api/events/:id` | Update event |
| DELETE | `/api/events/:id` | Delete event |

### Bookings

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/bookings` | Get all bookings |
| GET | `/api/bookings/:id` | Get booking by ID |
| POST | `/api/bookings` | Create new booking |
| PATCH | `/api/bookings/:id/cancel` | Cancel booking |

## Tech Stack

**Frontend:**
- React 18
- TypeScript
- Vite
- React Router
- TanStack Query
- Axios

**Backend:**
- Go 1.22
- Chi Router
- PostgreSQL
- sqlx

**DevOps:**
- Nx Monorepo
- Docker
- Docker Compose

## License

MIT
