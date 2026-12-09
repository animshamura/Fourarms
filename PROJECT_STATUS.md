# PROJECT_STATUS (stack: React + Go + PostgreSQL)

## Phase 1 foundation: PARTIAL
Verified in the build sandbox (PostgreSQL 16, Go 1.22.2, Node 22):
- Go: `go vet` and `go test -race` pass, 14 tests: tenant isolation incl. DB-level composite FKs, RBAC, privilege escalation blocked,
  uniform login errors, no credential leakage, append-only audit, deactivated-user tokens rejected, rate limiting, JWT/PBKDF2 unit tests
- Compiled server smoke-tested over HTTP (register, create department, permissions, audit)
- Frontend: strict TypeScript typecheck and production build pass; 3 Vitest tests (nav permission gating)

NOT verified: docker-compose, Dockerfiles and the CI workflow (never executed); the frontend was not exercised in a browser;
no end-to-end (Playwright) tests.

## Not implemented
MFA, refresh tokens, password reset, invitations, teams, projects/tasks/meetings, Row-Level Security, Redis, pgvector, Temporal;
ALL of INTEL, FLOW, GUARD, NEXUS and the AI layer; billing; observability beyond JSON request logs.

## NEXT TASK
1. Run `docker compose up --build` and fix anything broken.
2. Add Playwright e2e (register -> create department -> audit visible; member cannot see audit).
3. Phase 2: employee update/delete, teams, invitations, notifications table and API.
