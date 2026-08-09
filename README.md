# Keyloop Unified Document Viewer

Backend implementation for **Scenario D: The Unified Document Viewer** from the
Keyloop Technical Assessment.

A single VIN search aggregates documents from two mocked dealership systems
(Sales + Service) in parallel and returns one consolidated list with source
attribution. Search history is persisted in PostgreSQL.

## Requirements covered

- Unified VIN search API
- Parallel requests to mocked Sales and Service HTTP APIs
- Consolidated documents with explicit `source` on each item
- Persistent PostgreSQL search history
- Structured logging, health checks, graceful shutdown
- Automated tests for aggregation, partial failure, validation and HTTP clients

## Quick start

### Option A – local Go process + Docker Postgres

```bash
docker compose up -d postgres
go mod tidy
go test ./...
go run ./cmd/server
```

### Option B – full stack in Docker

```bash
docker compose up --build
```

## Example requests

Health:

```bash
curl -sS http://localhost:8080/health
```

Aggregate documents for a VIN:

```bash
curl -sS http://localhost:8080/api/v1/vehicles/WVWZZZ1JZXW000001/documents | jq
```

Example response shape:

```json
{
  "vin": "WVWZZZ1JZXW000001",
  "documents": [
    {
      "id": "sales-contract-000001",
      "name": "Sales Contract",
      "type": "contract",
      "source": "sales-system",
      "createdAt": "2024-03-17T10:00:00Z"
    },
    {
      "id": "service-mot-000001",
      "name": "MOT Certificate",
      "type": "inspection",
      "source": "service-system",
      "createdAt": "2024-06-05T10:00:00Z"
    }
  ],
  "sources": {
    "sales": { "status": "success" },
    "service": { "status": "success" }
  }
}
```

Invalid VIN:

```bash
curl -i http://localhost:8080/api/v1/vehicles/BAD/documents
```

## Configuration

| Variable | Default | Meaning |
|---|---|---|
| `HTTP_ADDR` | `:8080` | Public API listen address |
| `DATABASE_URL` | `postgres://keyloop:keyloop@localhost:5432/keyloop?sslmode=disable` | Postgres DSN |
| `SALES_BASE_URL` | `http://127.0.0.1:8081` | Sales system base URL |
| `SERVICE_BASE_URL` | `http://127.0.0.1:8082` | Service system base URL |
| `START_EMBEDDED_MOCKS` | `true` | Start in-process Sales/Service mocks |
| `SALES_MOCK_ADDR` | `:8081` | Embedded Sales mock listen address |
| `SERVICE_MOCK_ADDR` | `:8082` | Embedded Service mock listen address |
| `UPSTREAM_TIMEOUT` | `2s` | Per-upstream HTTP timeout |
| `SHUTDOWN_TIMEOUT` | `10s` | Graceful shutdown budget |

## Project layout

```text
cmd/server/                 API process entrypoint
internal/config/            Environment configuration
internal/domain/            Document models + VIN validation
internal/handler/           REST handlers
internal/service/           Parallel aggregation + persistence orchestration
internal/client/            Upstream HTTP clients
internal/mocksys/           Mocked Sales/Service HTTP APIs
internal/repository/        PostgreSQL search history
openapi.yaml                API contract for a future frontend
SYSTEM_DESIGN.md            Architecture document
docs/VIDEO_WALKTHROUGH.md   Script for the 5–10 minute recording
```

## Design assumptions

1. Partial upstream failure returns HTTP 200 with per-source status so available
   documents remain visible.
2. External systems are real HTTP APIs behind a `DocumentClient` interface;
   embedded mocks satisfy the assessment while remaining swappable.
3. PostgreSQL stores search history because the backend option requires a
   persistent database and the brief does not define a document store schema.
4. Aggregated documents are sorted by `createdAt` ascending.
5. VINs follow ISO 3779 (17 characters, excluding I, O, Q).

## Testing

```bash
go test ./...
go vet ./...
```

Core coverage includes:
- Parallel fan-out timing
- Partial and total upstream failure
- VIN validation
- Handler status codes
- HTTP client success/error paths
- Mock system document payloads

## API contract

See [`openapi.yaml`](./openapi.yaml).

## AI Collaboration Narrative

GenAI was used as an engineering collaborator, not as an unsupervised code owner.

Strategy:
1. Translate the assessment into explicit acceptance criteria and open questions.
2. Ask for architecture alternatives (client-side fan-out vs backend aggregator).
3. Choose the simplest backend that still demonstrates concurrency, resilience,
   persistence and observability.
4. Use GenAI for scaffolding (handlers, mocks, compose files, first-pass tests).
5. Manually review interfaces, failure paths, timeouts, logging and API contracts.
6. Add/adjust tests specifically for partial failure, invalid VINs and upstream
   HTTP errors rather than relying on happy-path generation.
7. Run `go test`, `go vet` and a live cURL smoke test before treating the work as done.
8. Keep ownership of design decisions (partial-failure policy, VIN rules, what to
   persist) even when AI drafted the first implementation.

Verification loop used throughout:
- Does this satisfy Scenario D literally?
- What happens when one dependency is slow or unavailable?
- Is the API clear enough for a stubbed frontend?
- Would I be comfortable extending this to real Sales/Service systems?

## Video walkthrough

Recording guidance and a timed outline live in
[`docs/VIDEO_WALKTHROUGH.md`](./docs/VIDEO_WALKTHROUGH.md).
