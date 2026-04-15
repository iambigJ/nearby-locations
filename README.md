# nearby-locations

A Go microservice for managing geographic locations (states and cities) and finding the closest cities to a given coordinate. Exposes both a **REST API** (Gin) and a **gRPC API** backed by PostgreSQL with PostGIS and Redis.

## Features

- Full CRUD for **States** and **Cities**
- **Closest cities** lookup using PostGIS `ST_Distance` / `ST_DWithin` with a configurable radius
- Dual transport: **HTTP (REST)** on `:8080` and **gRPC** on `:9090`
- Graceful shutdown with configurable timeouts
- Structured logging via `log/slog`
- Database seed script for Iran cities from a JSON dataset

## Tech Stack

| Layer       | Technology                        |
|-------------|-----------------------------------|
| Language    | Go 1.24+                          |
| HTTP        | Gin                               |
| gRPC        | google.golang.org/grpc            |
| Database    | PostgreSQL + PostGIS               |
| Cache       | Redis                             |
| Migrations  | Custom SQL (`migrations/`)        |

## Prerequisites

- Go 1.24+
- PostgreSQL with the **PostGIS** and **pgcrypto** extensions enabled
- Redis

## Getting Started

### 1. Clone and configure

```bash
git clone <repo-url>
cd nearby-locations
cp .env.example .env
# Edit .env to set your DATABASE_URL, REDIS_URL, etc.
```

### 2. Run database migrations

```bash
psql $DATABASE_URL -f migrations/00000-inti/up.sql
```

### 3. (Optional) Seed Iran cities

```bash
go run scripts/migrator.go
```

### 4. Run the server

```bash
go run cmd/main.go
```

The service starts both servers:

- HTTP → `http://localhost:8080`
- gRPC → `localhost:9090`

## Configuration

All configuration is via environment variables (`.env` file supported via `godotenv`).

| Variable                    | Default     | Description                                      |
|-----------------------------|-------------|--------------------------------------------------|
| `APP_ENV`                   | development | Application environment                          |
| `LOG_LEVEL`                 | info        | Logging level                                    |
| `ADDR`                      | `:8080`     | HTTP listen address                              |
| `GRPC_ADDR`                 | `:9090`     | gRPC listen address                              |
| `DATABASE_URL`              | —           | PostgreSQL connection string                     |
| `PG_MAX_CONNS`              | 10          | Max DB pool connections                          |
| `PG_MIN_CONNS`              | 1           | Min DB pool connections                          |
| `PG_MAX_ATTEMPTS`           | 5           | DB connection retry attempts                     |
| `PG_CONNECT_TIMEOUT_SECONDS`| 5           | DB connection timeout (seconds)                  |
| `PG_PING_TIMEOUT_SECONDS`   | 2           | DB ping timeout (seconds)                        |
| `REDIS_URL`                 | —           | Redis connection URL                             |
| `REDIS_HOST`                | localhost   | Redis host                                       |
| `REDIS_PORT`                | 6379        | Redis port                                       |
| `REDIS_PASSWORD`            | —           | Redis password                                   |
| `REDIS_DB`                  | 0           | Redis database index                             |
| `REDIS_POOL_SIZE`           | 10          | Redis connection pool size                       |
| `CITY_INSIDE_RADIUS_KM`     | 30          | Radius (km) to determine if a point is "inside" a city |

## REST API

Base path: `/api`

### States — `/api/states`

| Method | Path              | Description       |
|--------|-------------------|-------------------|
| GET    | `/api/states`     | List all states   |
| GET    | `/api/states/:id` | Get state by ID   |
| POST   | `/api/states`     | Create a state    |
| PUT    | `/api/states/:id` | Update a state    |
| DELETE | `/api/states/:id` | Delete a state    |

### Cities — `/api/cities`

| Method | Path                    | Description                              |
|--------|-------------------------|------------------------------------------|
| GET    | `/api/cities`           | List cities (supports `state_id`, `limit`, `page`) |
| GET    | `/api/cities/closest`   | Find closest cities to a coordinate (`lat`, `long`/`lon`) |
| GET    | `/api/cities/:id`       | Get city by ID                           |
| POST   | `/api/cities`           | Create a city                            |
| PUT    | `/api/cities/:id`       | Update a city                            |
| DELETE | `/api/cities/:id`       | Delete a city                            |

#### Closest cities query params

```
GET /api/cities/closest?lat=35.6892&long=51.3890
```

Returns a list of cities ordered by distance, with an `isInside` flag indicating whether the coordinate falls within `CITY_INSIDE_RADIUS_KM` of that city.

## gRPC API

The proto definition lives in `proto/nearby_locations.proto`. Two services are registered:

- **StateService** — `ListStates`, `GetState`, `CreateState`, `UpdateState`, `DeleteState`
- **CityService** — `ListCities`, `GetCity`, `CreateCity`, `UpdateCity`, `DeleteCity`, `GetClosestCities`

gRPC server reflection is enabled, so you can explore the API with tools like [grpcurl](https://github.com/fullstorydev/grpcurl) or [Postman](https://www.postman.com/).

## Project Structure

```
.
├── cmd/
│   └── main.go              # Entry point
├── internal/
│   ├── app/                 # App wiring (container, router, gRPC server)
│   ├── city/                # City domain (model, service, repository, handlers)
│   ├── state/               # State domain (model, service, repository, handlers)
│   ├── middleware/          # HTTP middleware (logger, filter)
│   └── interceptor/         # gRPC interceptors (logger)
├── migrations/
│   ├── 00000-inti/up.sql    # Database schema
│   └── iran.json            # Iran cities seed data
├── pkg/
│   ├── cache/               # Redis client
│   ├── db/                  # PostgreSQL pool with retry
│   ├── env/                 # Env helpers
│   ├── logger/              # Structured logger setup
│   └── response/            # HTTP response helpers
├── proto/
│   └── nearby_locations.proto
├── scripts/
│   └── migrator.go          # Seed script for Iran cities
└── .env.example
```

## Postman Collection

A Postman collection is included at `nearby-locations.postman_collection.json` for quick API testing.
