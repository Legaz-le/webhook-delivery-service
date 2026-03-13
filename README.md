# Webhook Delivery Service

A webhook relay service that receives, stores, and reliably delivers webhooks to registered endpoints. If delivery fails, it retries up to 3 times.

## What it does

1. You register an endpoint (a URL you want webhooks delivered to)
2. A sender POSTs a webhook to this service
3. The service stores the event and queues it
4. A background worker picks it up and forwards the payload to your endpoint
5. If delivery fails (network error or 5xx response), it retries up to 3 times
6. All events and delivery attempts are visible in the dashboard

## Tech Stack

- **Go** — HTTP server, background worker
- **PostgreSQL** — stores endpoints, events, delivery attempts
- **Redis** — queue for webhook delivery jobs
- **GraphQL (gqlgen)** — dashboard API
- **React + Apollo Client** — frontend dashboard

## Project Structure

```
cmd/server/main.go      — entry point
internal/
  domain/               — data models
  repository/           — repository interfaces
  postgres/             — PostgreSQL implementations
  service/              — business logic
  handler/              — REST HTTP handlers
  queue/                — Redis queue
  worker/               — background delivery worker
graph/                  — GraphQL schema and resolvers
frontend/               — React dashboard
migrations/             — SQL migration files
```

## REST API

| Method | Path | Description |
|--------|------|-------------|
| POST | `/endpoints` | Register a new endpoint |
| GET | `/endpoints` | List all endpoints |
| DELETE | `/endpoints/:id` | Delete an endpoint |
| POST | `/webhooks/:endpoint_id` | Receive a webhook |
| GET | `/events` | List all events |
| GET | `/events/:id` | Get a single event |
| GET | `/events/:id/attempts` | Get delivery attempts for an event |

GraphQL available at `/query`. Playground at `/playground`.

## Setup

### Requirements

- Go 1.21+
- PostgreSQL
- Redis
- Bun (for frontend)

### Database

```bash
sudo service postgresql start
sudo service redis-server start

sudo -u postgres psql -c "CREATE USER youruser WITH PASSWORD 'yourpassword';"
sudo -u postgres psql -c "CREATE DATABASE webhook_service OWNER youruser;"

psql -U youruser -d webhook_service -h localhost -f migrations/001_init.sql
```

### Run the backend

```bash
export DATABASE_URL="postgres://youruser:yourpassword@localhost:5432/webhook_service"
export REDIS_URL="localhost:6379"
go run ./cmd/server/main.go
```

### Run the frontend

```bash
cd frontend
bun install
bun run dev
```

Dashboard available at `http://localhost:5173`.

## Usage Example

1. Add an endpoint in the dashboard (or via API)
2. Send a webhook to that endpoint:

```bash
curl -X POST http://localhost:8080/webhooks/1 \
  -H "Content-Type: application/json" \
  -d '{"event": "user.created", "data": {"id": 42}}'
```

3. The worker delivers the payload to your registered URL
4. Check the Events tab in the dashboard to see delivery status and attempts
