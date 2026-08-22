# OMS

OMS is a Go-based order management system built as a modular monolith.

The application contains user, order, billing, email, authentication, and eventing areas. All modules run in one application process, while RabbitMQ is used for asynchronous event delivery between modules.

## Architecture

```text
HTTP API (Goa) -> Application modules -> PostgreSQL / Redis
                                  -> Eventing / RabbitMQ
```

The email flow uses the outbox pattern. A business operation writes its database record and an event to PostgreSQL in one transaction. A background publisher reads pending events from `outbox_events`, publishes them to RabbitMQ, and the email handler renders and sends the email.

## Technology

- Go 1.25+
- Goa, PostgreSQL, pgx, and sqlc
- Redis for session-based authentication
- RabbitMQ with Watermill and CQRS event handling
- SMTP for email delivery
- Dynamic email templates stored in PostgreSQL

## Prerequisites

Install Go, PostgreSQL, Redis, RabbitMQ, sqlc, and the Goa CLI. RabbitMQ must be running before starting the application.

## Configuration

Copy the example environment file:

```powershell
Copy-Item .env.example .env
```

Update `.env` with your local credentials:

```env
POSTGRES_URL=postgres://postgres:password@localhost:5432/oms
REDIS_ADDR=localhost:6379
REDIS_DB=0
RABBITMQ_URL=amqp://guest:guest@localhost:5672/
RABBITMQ_CONSUMER_GROUP=oms
HTTP_ADDR=:3000
SMTP_HOST=smtp.mailtrap.io
SMTP_PORT=2525
SMTP_USERNAME=your-mailtrap-username
SMTP_PASSWORD=your-mailtrap-password
SMTP_FROM=no-reply@example.com
```

Never commit `.env`; keep credentials local or in a secret manager.

## Database setup

Apply [`sqlc/schema.sql`](sqlc/schema.sql) to PostgreSQL before starting the application. It includes users, email templates, and the outbox table.

For an existing database, apply the outbox table separately if needed:

```sql
CREATE TABLE outbox_events(
  id VARCHAR(80) PRIMARY KEY,
  event_type VARCHAR(150) NOT NULL,
  payload JSONB NOT NULL,
  status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
  attempts INT NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  published_at TIMESTAMPTZ
);
```

## Install and run

```powershell
go mod download
sqlc generate -f sqlc/sqlc.yaml
go run .\cmd\service\main.go
```

Run tests:

```powershell
go test ./...
```

The API listens on `http://localhost:3000` by default.

## Email templates

Templates are stored in PostgreSQL and managed through the email API. They contain a key, subject, HTML body, text body, declared variables, version, and publication status.

Dynamic values use Go template syntax:

```text
Welcome {{.UserFirstName}}
```

Every variable used in a subject or body must also be declared. Templates are validated before saving or publishing. The `welcome_email` template must be published for signup emails to work.

## Signup email flow

```text
Signup -> user + EmailRequested in one transaction
       -> outbox publisher -> RabbitMQ
       -> EmailRequestHandler -> template -> SMTP/Mailtrap
```

## Project structure

```text
cmd/service/              Application entry point
design/                   Goa API designs
gen/                      Generated Goa code
internal/app/             Application wiring and infrastructure
internal/authenticate/    Session authentication
internal/user/            User module
internal/order/           Order module
internal/email/           Email templates, rendering, and delivery
internal/eventing/        Watermill, RabbitMQ, CQRS, and outbox support
sqlc/                     PostgreSQL schema and sqlc configuration
```

## Current limitations

- Outbox idempotency and dead-letter handling are not implemented yet.
- The signup event currently uses the user's email address for lookup.
- Production deployments should use database migrations instead of applying the complete schema manually.

