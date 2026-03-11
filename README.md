# Product & Notification Microservices

Two Go microservices communicating through AWS SQS:

| Service | Responsibilities |
|---|---|
| **products-service** | CRUD API for products, sends events to SQS |
| **notifications-service** | Consumes SQS events and logs them |

## Tech Stack

- **Go 1.24** — Chi router, `database/sql`, `log/slog`
- **PostgreSQL 16** — storage, migrations via golang-migrate
- **AWS SQS** (LocalStack) — async messaging between services
- **Prometheus** — product create/delete counters + HTTP duration histogram

## Quick Start

```bash
# start all services
make up

# check logs
make logs

# run unit tests (locally)
make test

# stop and clean up
make down
```

After `make up` finishes:

| URL | Description |
|---|---|
| `http://localhost:8080/health` | Products service health check |
| `http://localhost:8080/api/v1/products` | Products API |
| `http://localhost:8080/metrics` | Prometheus metrics |
| `http://localhost:9090` | Prometheus UI |

## API

### Create a product

```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{"name": "Laptop", "description": "Gaming laptop", "price": 1299.99}'
```

### List products (paginated)

```bash
curl "http://localhost:8080/api/v1/products?page=1&page_size=10"
```

### Delete a product

```bash
curl -X DELETE http://localhost:8080/api/v1/products/{id}
```

## Project Structure

```
├── docker-compose.yml
├── Makefile
├── prometheus/
│   └── prometheus.yml
├── products-service/
│   ├── cmd/main.go                  # entry point
│   ├── internal/
│   │   ├── config/                  # env-based configuration
│   │   ├── model/                   # domain types & validation
│   │   ├── repository/              # PostgreSQL data access
│   │   ├── service/                 # business logic + tests
│   │   ├── handler/                 # HTTP handlers + tests
│   │   ├── broker/                  # SQS publisher
│   │   └── metrics/                 # Prometheus metrics
│   ├── migrations/
│   └── Dockerfile
└── notifications-service/
    ├── cmd/main.go                  # entry point
    ├── internal/
    │   ├── config/
    │   └── consumer/                # SQS long-poll consumer
    └── Dockerfile
```

## Running Tests

```bash
make test
```

Tests cover the service layer (create / delete / list with validation, pagination, event publishing) and the HTTP handler layer (success paths, bad requests, 404s).
