# CorridorOps

CorridorOps is a production-style backend for resilient operation of urban underground utility corridors. The theme was selected from China News Service's 2026-08-18 rolling story “管线入廊，城市‘里子’更强韧”. The service coordinates corridor sections, environmental inspection windows, confined-space entry permits, technician certifications, service vehicles, maintenance interventions, evidence, audit events, and durable retry jobs.

The application is intentionally server-only. It uses Go 1.22, SQLite with ordered migrations and real SQL, transactional cross-entity workflows, optimistic versions, idempotency scopes, structured audit records, a durable outbox worker, cancellation propagation, restart recovery, stable pagination, request IDs, health/readiness endpoints, and graceful shutdown. Tests do not require an online service.

## Run

```bash
mkdir -p data
GOTOOLCHAIN=local go run ./cmd/server
curl -fsS http://127.0.0.1:8080/healthz
curl -fsS http://127.0.0.1:8080/readyz
```

Environment variables include `CORRIDOROPS_ADDR`, `CORRIDOROPS_DB`, `CORRIDOROPS_TENANT`, `CORRIDOROPS_WORKER_INTERVAL`, `CORRIDOROPS_WORKER_BATCH`, and `CORRIDOROPS_SHUTDOWN_TIMEOUT`.

## Core workflows

- Inspect: register a corridor and sections, confirm a safe environmental window, and reject conflicting occupancy.
- Plan: approve a constrained maintenance plan, reserve access slots, verify staff certifications, and bind an entry permit.
- Execute: deploy a service vehicle and technicians, start interventions only after isolation, collect evidence, and close related state atomically.
- Recover: replay durable outbox work after restart, enforce idempotency and optimistic versions, retain audit causality, and stop workers without abandoning in-flight work.

## Verification

```bash
GOTOOLCHAIN=local go test ./... -count=1
GOTOOLCHAIN=local go test -race ./... -count=1
GOTOOLCHAIN=local go vet ./...
GOTOOLCHAIN=local go build ./...
docker build -t corridorops .
```
