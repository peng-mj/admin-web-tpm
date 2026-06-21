# Admin Web TPM

A lightweight full-stack template with React Admin frontend and Go Echo backend, featuring embedded frontend assets in a single binary.

## Features

- **Frontend**: React Admin with Vite for fast development and production builds
- **Backend**: Go with Echo framework
- **Authentication**: JWT stateless authentication
- **Database**: SQLite with GORM (easy to switch to PostgreSQL/MySQL)
- **Single Binary**: Frontend assets embedded into Go binary using `embed` directive
- **Docker Support**: Multi-stage Docker build and docker-compose
- **CRUD Example**: Complete User management with React Admin

## Project Structure

```
admin-web-tpm/
├── frontend/                    # React Admin frontend
│   ├── public/
│   ├── src/
│   │   ├── components/         # React components
│   │   ├── providers/          # AuthProvider, dataProvider
│   │   ├── pages/              # Admin pages (Dashboard, CRUD resources)
│   │   ├── App.tsx             # Main app component
│   │   └── main.tsx            # Entry point
│   ├── package.json
│   └── vite.config.ts          # Vite config (outputs to backend)
├── backend/                    # Go Echo backend
│   ├── cmd/
│   │   └── server/
│   │       └── main.go         # Application entry point
│   ├── internal/
│   │   ├── api/                # HTTP handlers, middleware
│   │   ├── auth/               # JWT auth logic
│   │   ├── models/             # Database models (User, etc.)
│   │   ├── config/             # Configuration loading (pflag + JSON)
│   │   ├── embed/              # Embedded filesystem for frontend assets
│   │   └── db/                 # Database connection & migrations
│   ├── go.mod
│   └── go.sum
├── Dockerfile                  # Multi-stage Docker build
├── docker-compose.yml          # Container orchestration
├── Makefile                    # Build automation
└── README.md
```

## Quick Start

### Prerequisites

- Go 1.22+
- Node.js 20+
- Make (optional, for build automation)

### Development Mode

1. **Install dependencies:**

```bash
# Frontend
cd frontend
npm install

# Backend
cd ../backend
go mod download
```

2. **Start development servers:**

```bash
# Terminal 1 - Start Go backend
cd backend
go run ./cmd/server

# Terminal 2 - Start frontend dev server (with API proxy)
cd frontend
npm run dev
```

The frontend will be available at `http://localhost:5173` and the API at `http://localhost:8080`.

Default login credentials:
- Username: `admin`
- Password: `admin123`

### Production Build

Build the complete application with embedded assets:

```bash
make build-all
```

This will:
1. Build the frontend with Vite
2. Output frontend assets to `backend/internal/embed/dist/`
3. Build the Go binary with embedded assets
4. Create `./bin/server` (single binary)

Run the production server:

```bash
./bin/server
```

### Docker

Build and run with Docker:

```bash
make docker-build
make docker-run
```

Or directly:

```bash
docker-compose up
```

## Configuration

The application uses a configuration system with default values, JSON file support, and CLI flags.

### Default Configuration

On first run, the application automatically generates a `config.json` file with a random JWT secret:

```json
{
  "server": {
    "port": 8080,
    "host": "0.0.0.0"
  },
  "auth": {
    "jwt_secret": "<randomly-generated>",
    "expire_hours": 24
  },
  "database": {
    "path": "./data/admin.db"
  },
  "frontend": {
    "dist_path": "./internal/embed/dist"
  }
}
```

### CLI Flags

Override any configuration via CLI flags:

```bash
./bin/server -port 9000 -db-path /var/data/admin.db
```

Available flags:
- `-config`: Path to config file (default: `config.json`)
- `-port`: Server port
- `-host`: Server host
- `-jwt-secret`: JWT secret key
- `-jwt-expire`: JWT expiration in hours
- `-db-path`: Database path

### Priority Order

1. Code defaults (fallback)
2. JSON config file (if exists)
3. CLI flags (highest priority)

## API Endpoints

### Public Routes

- `POST /api/login` - User login, returns JWT token

### Protected Routes (require JWT)

- `GET /api/me` - Get current user info
- `GET /api/users` - List users (with pagination)
- `GET /api/users/:id` - Get single user
- `POST /api/users` - Create user
- `PUT /api/users/:id` - Update user
- `DELETE /api/users/:id` - Delete user

- `GET /api/health` - Health check

### Authentication

Include the JWT token in the Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

## Makefile Targets

- `make build-prod` - Build frontend for production
- `make build-backend` - Build Go binary
- `make build-all` - Build everything
- `make run-dev` - Start development servers
- `make run-prod` - Run production binary
- `make clean` - Clean build artifacts
- `make docker-build` - Build Docker image
- `make docker-run` - Run Docker container

## Development

### Frontend Development

The frontend uses:
- **React Admin** - Admin panel framework
- **Vite** - Fast build tool and dev server
- **TypeScript** - Type safety

Key files:
- `frontend/src/App.tsx` - Main React Admin setup
- `frontend/src/providers/authProvider.tsx` - JWT authentication
- `frontend/src/providers/dataProvider.ts` - API data provider
- `frontend/src/pages/users.tsx` - User CRUD example

### Backend Development

The backend uses:
- **Echo** - HTTP framework
- **GORM** - ORM for database operations
- **JWT** - Stateless authentication
- **pflag** - CLI flag parsing
- **embed** - Frontend asset embedding

Key files:
- `backend/cmd/server/main.go` - Server entry point
- `backend/internal/config/config.go` - Configuration system
- `backend/internal/api/` - API handlers and middleware
- `backend/internal/auth/` - Authentication logic
- `backend/internal/models/` - Database models

### Adding New Resources

To add a new CRUD resource:

1. **Backend** (`backend/internal/models/`):
   ```go
   type Resource struct {
       ID        uint      `gorm:"primarykey" json:"id"`
       Name      string    `json:"name"`
       // ...
   }
   ```

2. **Backend** (`backend/internal/api/`):
   - Add CRUD handlers (List, Get, Create, Update, Delete)

3. **Frontend** (`frontend/src/pages/`):
   - Create React Admin views similar to `users.tsx`

4. **Frontend** (`frontend/src/App.tsx`):
   ```tsx
   <Resource name="resources" list={ResourceList} ... />
   ```

## Database

The application uses SQLite with GORM. To switch to PostgreSQL or MySQL:

1. Install the appropriate driver:
   ```bash
   go get gorm.io/driver/postgres
   ```

2. Update `backend/internal/db/db.go`:
   ```go
   import "gorm.io/driver/postgres"
   // ...
   DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
   ```

## License

MIT

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
