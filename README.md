# ProMentor Monolith

ProMentor is an enterprise mentorship platform structured as a modular monolith in Go (Chi router, GORM with PostgreSQL, Redis) with modern Angular 22 frontends.

## Architecture

ProMentor is structured as a **Clean Architecture Monorepo**. The Go backend is isolated in `backend/` with domain separation, and web clients are grouped under `apps/`:

```
promentor/
├── apps/
│   ├── web/             # Main Mentee & Mentor Angular 22 Web Application
│   └── admin/           # Platform Governance & Admin Angular 22 Web Application
├── backend/             # Go Modular Monolith Backend
│   ├── cmd/
│   │   ├── server/      # Main application entry point (main.go)
│   │   ├── migrate/     # Database migration CLI
│   │   ├── seed/        # Database seed runner
│   │   └── createsuperuser/ # Admin user generator
│   ├── internal/        # Domain modules (Clean Architecture)
│   │   ├── admin/       # Platform metrics & admin management
│   │   ├── analytics/   # Aggregation, cohorts & event telemetry
│   │   ├── communication/ # Real-time WebSocket chat, rooms & attachments
│   │   ├── content/     # Articles, discussions, comments & assessments
│   │   ├── enterprise/  # Organizations, SSO & SCIM 2.0
│   │   ├── insights/    # AI mentorship recommendations & trends
│   │   ├── marketplace/ # Packages, credit vouchers & waitlists
│   │   ├── match/       # Mentor search & recommendation
│   │   ├── notification/ # Push, email & in-app notifications
│   │   ├── payment/     # Transactions, Stripe billing, retainers & ledger
│   │   ├── review/      # Ratings, reviews & endorsements
│   │   ├── session/     # Booking, availability, goals & async teardowns
│   │   ├── trust/       # Verification, disputes & reporting
│   │   ├── user/        # Auth, MFA, passkeys & profiles
│   │   └── worker/      # Asynchronous outbox & background jobs
│   ├── pkg/             # Shared infrastructure & utilities
│   │   ├── auth/        # JWT authentication & claims
│   │   ├── config/      # Environment configuration & security checks
│   │   ├── db/          # PostgreSQL GORM connection & pooling
│   │   ├── email/       # Resilient SMTP mailer with circuit breaker
│   │   ├── encryption/  # AES-256-GCM encryption helpers
│   │   ├── logger/      # Zap structured logger
│   │   ├── middleware/  # RBAC permissions, auth, rate limiting & idempotency
│   │   ├── stripe/      # Stripe billing SDK wrapper with circuit breaker
│   │   └── telemetry/   # Metrics, OpenTelemetry & circuit breaker
│   ├── db/              # SQL database migrations
│   ├── docs/            # Generated OpenAPI / Swagger specifications
│   ├── Dockerfile       # Multi-stage Go production container
│   ├── go.mod
│   └── go.sum
├── deploy/              # K8s, Prometheus, and Grafana configurations
├── scripts/             # Production deployment orchestrators & audit scripts
├── Makefile             # Monorepo command runner
└── docker-compose.yml   # Multi-service compose (Postgres, Redis, Backend, Apps)
```

## Running the Application

### 1. Run With Docker Compose

```bash
docker compose up --build
```

The application will start and listen on `http://localhost:8080`.

### 2. Run Locally

Ensure PostgreSQL is running on `localhost:5432` with database `promentor` created using the SQL files in `init-scripts/`.

```bash
# Using Makefile (from root):
make build        # Compiles backend to ./bin/server
make run          # Runs the backend API
make web          # Starts web frontend (port 4200)
make admin        # Starts admin portal (port 4201)
make check-all    # Runs all tests across backend, web, and admin

# Or directly in backend/:
cd backend
go run ./cmd/server
```

## API Endpoints (Mounted at `/api/v1`)

### Health Check
- `GET /health` - Service health status

### Authentication (`/api/v1/auth`)
- `POST /api/v1/auth/register` - Register a new user (`mentee`, `mentor`, `admin`)
- `POST /api/v1/auth/login` - Authenticate and receive JWT and refresh tokens
- `POST /api/v1/auth/refresh` - Refresh access token using refresh token
- `POST /api/v1/auth/oauth/exchange` - Exchange single-use OAuth authorization code for tokens
- `POST /api/v1/auth/logout` - Invalidate authentication session
- `POST /api/v1/auth/forgot-password` - Request password reset email
- `POST /api/v1/auth/reset-password` - Reset password with one-time token

### Users & Profiles (`/api/v1/users`)
- `GET /api/v1/users/me` - Fetch authenticated user account details
- `GET /api/v1/users/me/profile` - Fetch authenticated user profile
- `PUT /api/v1/users/me/profile` - Update profile details
- `PATCH /api/v1/users/me/avatar` - Upload user profile avatar (multipart/form-data)
- `PATCH /api/v1/users/me/settings` - Update notification preferences

### Mentor Matching (`/api/v1/matches`)
- `GET /api/v1/matches/search` - Search mentors by industry & experience level

### Mentorship Sessions (`/api/v1/sessions`)
- `POST /api/v1/sessions/availability` - Set mentor recurring weekly availability
- `GET /api/v1/sessions/availability` - View mentor available time slots
- `POST /api/v1/sessions` - Book a mentorship session
- `GET /api/v1/sessions/my` - View authenticated user scheduled sessions
- `GET /api/v1/sessions/{id}` - View specific mentorship session details

### Communication (`/api/v1/messages` & `/api/v1/video`)
- `GET /api/v1/messages/{peerID}` - Get conversation message history
- `POST /api/v1/messages` - Send direct chat message
- `POST /api/v1/messages/{peerID}/read` - Mark messages from peer as read
- `GET /api/v1/messages/ws` - Real-time WebSocket connection
- `GET /api/v1/video/room/{sessionID}` - Ephemeral video room credentials

### Payments (`/api/v1/payments`)
- `POST /api/v1/payments` - Process payment for a session
- `GET /api/v1/payments` - View user payment transactions
- `GET /api/v1/payments/{id}` - View specific payment details

### Reviews (`/api/v1/reviews`)
- `POST /api/v1/reviews` - Submit review for completed session
- `GET /api/v1/reviews/user/{userID}` - Get reviews received by a user
- `GET /api/v1/reviews/session/{sessionID}` - Get review for a specific session

### Content & Learning (`/api/v1/content`)
- `GET /api/v1/content` - Browse published articles and discussions
- `GET /api/v1/content/{id}` - View specific content item
- `POST /api/v1/content` - Publish an article or discussion post

### Admin Operations (`/api/v1/admin`)
- `GET /api/v1/admin/stats` - Platform statistics (user counts, sessions, payments)
