# Video Walkthrough Script (5–10 minutes)

Use this outline when recording your submission video.

## Suggested timing

| Minute | Topic |
|---|---|
| 0:00–0:45 | Intro: name, role, Scenario D backend choice |
| 0:45–2:30 | System design walkthrough (`SYSTEM_DESIGN.md`) |
| 2:30–5:00 | Implementation highlights (code tour) |
| 5:00–6:30 | AI collaboration story |
| 6:30–8:30 | Live demo (health + VIN search + invalid VIN) |
| 8:30–9:30 | Learnings / challenges / what you'd do next |
| 9:30–10:00 | Close |

## Talking points

### Intro
- Chose Scenario D (Operate domain): Unified Document Viewer.
- Implemented the backend: Go REST API, parallel upstream aggregation,
  PostgreSQL search history, mocked Sales/Service HTTP APIs.
- Stubbed the frontend with OpenAPI + cURL.

### Design
- Show the architecture diagram in `SYSTEM_DESIGN.md`.
- Emphasise parallel fan-out, partial-failure policy, and why search history is
  the persisted entity.
- Mention observability (structured logs + health) and future metrics/tracing.

### Implementation
- `internal/service`: WaitGroup fan-out/fan-in + merge/sort.
- `internal/client`: real HTTP clients with timeouts.
- `internal/mocksys`: embedded Sales/Service mocks started with the process.
- `internal/repository`: Postgres audit table.
- Tests proving parallelism and partial failure.

### AI collaboration (1–2 minutes)
- Used GenAI for scaffolding and alternative architectures.
- Personally owned acceptance criteria, failure policy and verification.
- Forced failure-path tests instead of trusting generated happy paths.
- Final quality gate: tests + vet + manual smoke.

### Live demo commands

```bash
docker compose up --build -d
curl -sS http://localhost:8080/health | jq
curl -sS http://localhost:8080/api/v1/vehicles/WVWZZZ1JZXW000001/documents | jq
curl -i http://localhost:8080/api/v1/vehicles/BAD/documents
go test ./...
```

Call out that each document includes `source: sales-system|service-system` and
that `sources` reports per-system status.

### Close
- Learned value of making ambiguity explicit (partial failure).
- Challenge: balancing assessment completeness with keeping the design small.
- Next: authn/z, metrics/tracing, caching of hot VINs, real upstream adapters.
