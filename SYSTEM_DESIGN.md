# System Design – Unified Document Viewer (Scenario D)

## 1. Scope

Scenario D asks for a single VIN search that aggregates documents from two mocked
dealership systems (Sales System API and Service System API). The backend makes
parallel upstream requests and returns one consolidated document list with the
source system identified on every item.

This submission implements the **backend service layer** fully (REST API +
PostgreSQL). The UI is stubbed via cURL examples and an OpenAPI contract.

## 2. Architecture

```text
┌──────────────┐
│ Client / cURL│
└──────┬───────┘
       │ GET /api/v1/vehicles/{vin}/documents
       v
┌──────────────────────────────────────────────┐
│              API Process (Go)                │
│  ┌────────────┐   ┌──────────────────────┐   │
│  │ HTTP Layer │──▶│ Document Aggregator  │   │
│  └────────────┘   └──────────┬───────────┘   │
│                              │ parallel      │
│                    ┌─────────┴─────────┐     │
│                    v                   v     │
│           Sales HTTP Client   Service HTTP   │
│                    │                   │     │
│                    v                   v     │
│           Embedded Sales Mock Embedded Svc   │
│               (:8081)           Mock (:8082) │
│  ┌───────────────────────────────────────┐   │
│  │ PostgreSQL search-history repository  │   │
│  └───────────────────────────────────────┘   │
└──────────────────────────────────────────────┘
```

Embedded mocks keep the local demo self-contained. In production they are replaced
by real Sales/Service base URLs without changing aggregator logic.

## 3. Component Roles

| Component | Role |
|---|---|
| HTTP Handler | Validates VIN, method and path; returns JSON |
| Document Service | Fan-out/fan-in orchestration, merge, sort, audit write |
| HTTP Clients | Call upstream document APIs with bounded timeouts |
| Mock Systems | Represent Sales and Service dealership APIs |
| PostgreSQL Repository | Persists search history for auditability |
| Health Endpoint | Reports process + database readiness |

## 4. Data Flow

1. Client calls `GET /api/v1/vehicles/{vin}/documents`.
2. Handler validates ISO 3779 VIN shape and propagates request context.
3. Aggregator starts Sales and Service HTTP calls concurrently.
4. Each client returns documents or an error.
5. Successful documents are merged and sorted by `createdAt`.
6. Per-source status is attached (`success` / `error`).
7. Search metadata is written to PostgreSQL.
8. Aggregated JSON response is returned (HTTP 200 even on partial failure).

### Partial-failure policy

If one upstream fails, documents from the healthy source are still returned. This
keeps the viewer useful during brownouts and makes degraded behaviour explicit in
`sources`.

## 5. Technology Choices

| Technology | Justification |
|---|---|
| Go | First-class concurrency, small deployable binary, strong stdlib HTTP |
| `net/http` | Minimal, testable REST surface without framework lock-in |
| PostgreSQL | Durable relational store required by the backend option |
| `pgx` pool | Efficient pooled connections and simple SQL |
| Docker Compose | Reproducible local stack (API + Postgres + mocks) |
| `slog` | Structured JSON logs for request and dependency events |
| OpenAPI 3 | Explicit contract for a stubbed frontend consumer |

## 6. Reliability & Performance

- Upstream calls run in parallel so end-to-end latency ≈ max(sales, service).
- Each HTTP client has a hard timeout (`UPSTREAM_TIMEOUT`, default 2s).
- Request cancellation propagates through context to upstream calls.
- Persistence failures are logged and do not fail the user-facing response once
  aggregation has completed (search history is best-effort audit data).
- Graceful shutdown drains in-flight requests on SIGINT/SIGTERM.

## 7. Scalability

- API process is stateless aside from Postgres writes → horizontal scale behind a load balancer.
- Upstream clients share Go's HTTP transport connection pooling.
- Search history can later be partitioned by time or VIN prefix.
- Mocks are process-local; production adapters point at managed services.

## 8. Observability

Current:
- Structured request logs: method, path, status, duration_ms
- Warning logs for upstream failures
- Error logs for persistence failures
- `/health` checks Postgres connectivity

Next (production):
- Metrics: request rate/latency, upstream latency/error rate, partial-failure rate
- Tracing: root span per request with child spans for Sales/Service/DB

## 9. Security Assumptions

- VIN input is validated and response bodies are size-limited on upstream reads.
- DB credentials come from environment variables, never source control.
- TLS and authentication would sit at the platform edge in a real deployment.

## 10. Ambiguities & Decisions

| Ambiguity | Decision |
|---|---|
| Behaviour when one upstream is down | Partial success with per-source status |
| What to persist in the required DB | Search history / audit metadata |
| Exact VIN rules | ISO 3779: 17 chars, exclude I/O/Q |
| Frontend scope | Stubbed with OpenAPI + cURL harness |

## 11. GenAI Collaboration (Design Phase)

GenAI was used to:
1. Expand the brief into acceptance criteria and open questions.
2. Compare architecture options (BFF aggregator vs. client-side fan-out).
3. Draft an initial component diagram and persistence approach.
4. Challenge partial-failure and timeout behaviour.

Human ownership covered final architecture selection, API contract, failure policy,
and review of generated scaffolding against the assessment criteria.
