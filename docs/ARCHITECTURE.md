# FOUR ARMS architecture (v0.2: React + Go + PostgreSQL)

Modular monolith: one Go binary (`go-backend/cmd/server`), one PostgreSQL database, one React SPA.

## Tenancy and security model
- Shared schema; every org-owned table has `organization_id`.
- Database-level isolation: composite foreign keys `(id, organization_id)` make cross-tenant links impossible even with raw SQL (tested).
- Application-level isolation: every query filters by the authenticated principal's org; other tenants' IDs behave like missing IDs.
- Tokens: HS256 JWT (30 min), re-validated against the DB on every request so deactivation is immediate. Fixed header; `alg=none` rejected.
- Passwords: PBKDF2-HMAC-SHA256, 600k iterations (stdlib only; argon2id is a possible upgrade).
- RBAC: permission codes -> per-org roles -> users, enforced server-side per route; the UI only hides links.
- Audit: append-only table (trigger blocks UPDATE/DELETE), written in the same transaction as the change.
- Rate limiting on register/login, per TCP peer (use a trusted proxy for real client IPs).

## Layout
- `go-backend/internal/auth` password hashing and JWT
- `go-backend/internal/db` connection and embedded SQL migrations
- `go-backend/internal/app` HTTP handlers and middleware
- `frontend/src` React + TypeScript + React Query + React Router

## Status
Implemented: identity, organizations, users, RBAC, departments, employees, audit, teams, invitations, notifications.
Module MVP implemented: INTEL metrics/knowledge entities, FLOW projects/tasks/approvals, GUARD risks/findings/policies, NEXUS integrations/webhooks/API keys.
Not implemented as production services: AI orchestration, integration delivery/API-key authentication middleware, workflow automation, billing, advanced reporting, MFA, Row-Level Security.
