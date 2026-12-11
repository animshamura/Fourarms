<div align="center">

# Four Arms

**A multi-tenant organization workspace: accounts, role-based access, people records and an append-only audit trail.**

*Understand. Execute. Protect. Connect. Monitor*

![Status](https://img.shields.io/badge/status-MVP%20release-orange)
![Go](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white)
![React](https://img.shields.io/badge/React-18-61DAFB?logo=react&logoColor=black)
![TypeScript](https://img.shields.io/badge/TypeScript-5.6-3178C6?logo=typescript&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white)

<img src="docs/screenshots/03-dashboard-overview.png" alt="Four Arms workspace overview" width="92%">

</div>

> **Project status:** MVP release, **not production ready**. CORE, INTEL, FLOW, GUARD and NEXUS have implemented MVP capabilities; enterprise hardening and deeper integrations remain outstanding. See [PROJECT_STATUS.md](PROJECT_STATUS.md) for verified scope and remaining limitations.

---

## Table of contents

1. [Project overview](#1-project-overview)
2. [Screenshots](#2-screenshots)
3. [System design](#3-system-design)
4. [Tech stack](#4-tech-stack)
5. [Project index](#5-project-index)
6. [API reference](#6-api-reference)
7. [Getting started](#7-getting-started)
8. [Cloud deployment](#8-cloud-deployment)
9. [Configuration](#configuration)
10. [Testing](#10-testing)
11. [Security](#11-security)
12. [Roadmap](#12-roadmap)

---

## 1. Project overview

Four Arms is designed as an enterprise operating-intelligence platform built around four capabilities, unified by a shared core:

| Arm | Purpose | Status |
| --- | --- | --- |
| **CORE** | Multi-tenancy, authentication, RBAC, audit | Implemented |
| **INTEL** | Workspace metrics and knowledge entities | MVP implemented |
| **FLOW** | Projects, tasks and approvals | MVP implemented |
| **GUARD** | Risks, findings and policies | MVP implemented |
| **NEXUS** | Integrations, webhooks and API keys | MVP implemented |

### What works today

- **Organization registration and sign-in** with a per-organization workspace
- **Server-enforced RBAC**: permission codes grouped into per-org roles, checked on every protected route
- **Tenant isolation** at both the application layer and database layer (composite foreign keys)
- **Departments, employees and teams** with search, filtering and tenant-scoped management
- **Invitations and in-app notifications**
- **INTEL** workspace summaries, metrics and knowledge entities
- **FLOW** projects, tasks and approvals
- **GUARD** risks, security findings and policies
- **NEXUS** integrations, webhooks and API-key management
- **Append-only audit log**, written in the same transaction as the change it records
- **Responsive UI** for desktop and mobile

---

## 2. Screenshots

Twenty screenshots covering every screen of the app. They were captured from the React frontend with fictional demo data (a made-up organization, "Northwind Studio").

### Desktop

<table>
  <tr>
    <td><img src="docs/screenshots/01-login-desktop.png" alt="Sign in page"><br><sub><b>01 · Sign in</b></sub></td>
    <td><img src="docs/screenshots/02-register-desktop.png" alt="Create organization page"><br><sub><b>02 · Create organization</b></sub></td>
  </tr>
  <tr>
    <td><img src="docs/screenshots/03-dashboard-overview.png" alt="Workspace overview"><br><sub><b>03 · Workspace overview</b></sub></td>
    <td><img src="docs/screenshots/04-departments.png" alt="Departments"><br><sub><b>04 · Departments</b></sub></td>
  </tr>
  <tr>
    <td><img src="docs/screenshots/05-employees.png" alt="Employees"><br><sub><b>05 · Employees</b></sub></td>
    <td><img src="docs/screenshots/06-employees-search.png" alt="Employees filtered by search"><br><sub><b>06 · Employees (search)</b></sub></td>
  </tr>
  <tr>
    <td><img src="docs/screenshots/07-teams.png" alt="Teams"><br><sub><b>07 · Teams</b></sub></td>
    <td><img src="docs/screenshots/08-invitations.png" alt="Invitations"><br><sub><b>08 · Invitations</b></sub></td>
  </tr>
  <tr>
    <td><img src="docs/screenshots/09-notifications.png" alt="Notifications"><br><sub><b>09 · Notifications</b></sub></td>
    <td><img src="docs/screenshots/10-intel.png" alt="INTEL analytics and knowledge"><br><sub><b>10 · INTEL</b></sub></td>
  </tr>
  <tr>
    <td><img src="docs/screenshots/11-flow.png" alt="FLOW projects, tasks and approvals"><br><sub><b>11 · FLOW</b></sub></td>
    <td><img src="docs/screenshots/12-guard.png" alt="GUARD risks, findings and policies"><br><sub><b>12 · GUARD</b></sub></td>
  </tr>
  <tr>
    <td><img src="docs/screenshots/13-nexus.png" alt="NEXUS integrations and API"><br><sub><b>13 · NEXUS</b></sub></td>
    <td><img src="docs/screenshots/14-audit-log.png" alt="Audit logs"><br><sub><b>14 · Audit logs</b></sub></td>
  </tr>
</table>

### Mobile

<table>
  <tr>
    <td width="33%"><img src="docs/screenshots/15-login-mobile.png" alt="Mobile sign in"><br><sub><b>15 · Sign in</b></sub></td>
    <td width="33%"><img src="docs/screenshots/16-register-mobile.png" alt="Mobile create organization"><br><sub><b>16 · Create organization</b></sub></td>
    <td width="33%"><img src="docs/screenshots/17-dashboard-mobile.png" alt="Mobile overview"><br><sub><b>17 · Overview</b></sub></td>
  </tr>
  <tr>
    <td width="33%"><img src="docs/screenshots/18-employees-mobile.png" alt="Mobile employees"><br><sub><b>18 · Employees</b></sub></td>
    <td width="33%"><img src="docs/screenshots/19-flow-mobile.png" alt="Mobile FLOW"><br><sub><b>19 · FLOW</b></sub></td>
    <td width="33%"><img src="docs/screenshots/20-audit-mobile.png" alt="Mobile audit logs"><br><sub><b>20 · Audit logs</b></sub></td>
  </tr>
</table>

### Demo video

**Four Arms: Multi-Tenant Organization Workspace (Demo)**

Four Arms is a multi-tenant workspace for managing people, projects, security and integrations in one place. This short demo walks through the full application: [watch the demo (MP4, 71 s)](docs/demo/fourarms-demo.mp4).

Features shown:

- Organization sign-in with role-based access control
- Dashboard, departments, employees, teams and invitations
- INTEL: workspace metrics and knowledge entities
- FLOW: projects, tasks and approvals
- GUARD: risks, findings and policies
- NEXUS: integrations, webhooks and API keys
- Append-only audit log

Built with Go, React, TypeScript and PostgreSQL. All data shown is fictional.

---

## 3. System design

Four Arms is a **modular monolith**: one Go API binary, one PostgreSQL database and one React single-page app. This keeps deployment simple while the module boundaries (`auth`, `db`, `app`) stay clean enough to split later.

### 3.1 High-level architecture

```mermaid
flowchart LR
    U[User browser] --> SPA[React + TypeScript SPA]
    SPA -->|/api/v1| PROXY[Vite dev proxy<br/>or Nginx]
    PROXY --> API[Go HTTP API]

    subgraph API_Service[Go API service]
        direction TB
        MW[Middleware<br/>request log, rate limit, CORS]
        AUTHZ[JWT validation<br/>+ permission check]
        H[Handlers<br/>auth, users, departments,<br/>employees, audit]
        MW --> AUTHZ --> H
    end

    API --> MW
    H --> DB[(PostgreSQL 16)]
    API -. on startup .-> MIG[Embedded SQL migrations]
    MIG --> DB
```

### 3.2 Authenticated request flow

```mermaid
sequenceDiagram
    autonumber
    participant B as Browser (SPA)
    participant A as Go API
    participant D as PostgreSQL

    B->>A: POST /api/v1/auth/login (org, email, password)
    A->>D: Load user in organization
    A->>A: Verify PBKDF2 hash
    A-->>B: 200 JWT (30 min)

    B->>A: GET /api/v1/departments (Bearer JWT)
    A->>A: Verify signature and expiry
    A->>D: Re-check user is active, load permissions
    A->>A: Require department:read
    A->>D: SELECT ... WHERE organization_id = principal.org
    D-->>A: Rows
    A-->>B: 200 JSON
```

### 3.3 Data model

Every organization-owned table carries `organization_id`. Composite foreign keys `(id, organization_id)` make cross-tenant links impossible at the database level, even with hand-written SQL.

```mermaid
erDiagram
    ORGANIZATIONS ||--o{ USERS : has
    ORGANIZATIONS ||--o{ ROLES : defines
    ORGANIZATIONS ||--o{ DEPARTMENTS : owns
    ORGANIZATIONS ||--o{ EMPLOYEES : owns
    ORGANIZATIONS ||--o{ AUDIT_LOGS : records
    USERS ||--o{ USER_ROLES : assigned
    ROLES ||--o{ USER_ROLES : grants
    ROLES ||--o{ ROLE_PERMISSIONS : includes
    PERMISSIONS ||--o{ ROLE_PERMISSIONS : referenced_by
    DEPARTMENTS ||--o{ EMPLOYEES : contains

    ORGANIZATIONS { uuid id PK
                    text name
                    text slug UK }
    USERS         { uuid id PK
                    uuid organization_id FK
                    text email
                    text password_hash
                    bool is_active }
    ROLES         { uuid id PK
                    uuid organization_id FK
                    text name }
    PERMISSIONS   { uuid id PK
                    text code UK }
    DEPARTMENTS   { uuid id PK
                    uuid organization_id FK
                    text name }
    EMPLOYEES     { uuid id PK
                    uuid organization_id FK
                    uuid department_id FK
                    text full_name
                    text title }
    AUDIT_LOGS    { uuid id PK
                    uuid organization_id FK
                    uuid actor_user_id
                    text action
                    jsonb detail }
```

### 3.4 Design decisions

| Concern | Decision |
| --- | --- |
| **Tenancy** | Shared schema, `organization_id` on every org-owned table, composite FKs enforced by the database, and every query filtered by the authenticated principal's organization. Another tenant's IDs behave like missing IDs. |
| **Authentication** | HS256 JWT, 30 minute lifetime, fixed header, `alg=none` rejected. The user is re-validated against the database on every request, so deactivation takes effect immediately. |
| **Passwords** | PBKDF2-HMAC-SHA256, 600,000 iterations, standard library only. Login errors are uniform to avoid account enumeration. |
| **Authorization** | Permission codes → per-organization roles → users, enforced per route on the server. The UI only hides navigation. |
| **Audit** | `audit_logs` is append-only (a trigger rejects `UPDATE` and `DELETE`) and is written in the same transaction as the change. |
| **Abuse control** | In-memory rate limiting on register and login. |
| **Migrations** | Embedded SQL, applied automatically at API startup. |

### 3.5 Permissions

| Code | Allows |
| --- | --- |
| `org:manage` | Manage organization settings |
| `user:manage` | Create and manage users |
| `department:read` / `department:write` | View / create departments |
| `employee:read` / `employee:write` | View / create employees |
| `audit:read` | View the audit log |

---

## 4. Tech stack

| Layer | Technology |
| --- | --- |
| Frontend | React 18, TypeScript, React Router 6, TanStack Query 5, Vite 5, Vitest |
| Backend | Go 1.22 (standard `net/http`), `lib/pq` |
| Database | PostgreSQL 16 |
| Packaging | Docker, Docker Compose, Nginx (serves the SPA and proxies `/api`) |
| CI | GitHub Actions: `go vet`, `go test -race`, frontend build and tests |

---

## 5. Project index

```text
Fourarms/
├── frontend/                  React + TypeScript SPA
│   └── src/
│       ├── pages/             Login, Register, Dashboard, Core, INTEL, FLOW, GUARD, NEXUS
│       ├── api.ts             API client and token storage
│       ├── auth.tsx           Auth context
│       ├── nav.ts             Permission-gated navigation (+ nav.test.ts)
│       └── styles.css         Design system and responsive layout
├── go-backend/
│   ├── cmd/server/            API entry point
│   └── internal/
│       ├── app/               Routes, middleware, handlers, integration tests
│       ├── auth/              Password hashing and JWT
│       └── db/                Connection and embedded SQL migrations
├── docs/
│   ├── ARCHITECTURE.md        Tenancy and security model
│   ├── SECURITY.md            Known limitations and hardening notes
│   ├── screenshots/           The twenty images used in this README
│   └── demo/                  Demo video (MP4)
├── .github/workflows/ci.yml   Continuous integration
├── docker-compose.yml         db + api + web
├── .env.example               Configuration template
└── PROJECT_STATUS.md          Verified scope and next tasks
```

| Path | Purpose |
| --- | --- |
| [`go-backend/internal/app/server.go`](go-backend/internal/app/server.go) | Route table, auth middleware, rate limiter |
| [`go-backend/internal/app/auth_handlers.go`](go-backend/internal/app/auth_handlers.go) | Register, login, current user, create user |
| [`go-backend/internal/app/core_handlers.go`](go-backend/internal/app/core_handlers.go) | Departments, employees, teams, invitations and audit |
| [`go-backend/internal/app/modules_handlers.go`](go-backend/internal/app/modules_handlers.go) | INTEL, FLOW, GUARD and NEXUS MVP handlers |
| [`go-backend/internal/db/migrations/001_init.sql`](go-backend/internal/db/migrations/001_init.sql) | Core schema, seed permissions and audit trigger |
| [`go-backend/internal/db/migrations/003_four_arms_modules.sql`](go-backend/internal/db/migrations/003_four_arms_modules.sql) | INTEL, FLOW, GUARD and NEXUS module schema |
| [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) | Architecture notes |
| [`docs/SECURITY.md`](docs/SECURITY.md) | Security notes |

---

## 6. API reference

Base path `/api/v1`. Protected routes need `Authorization: Bearer <token>`.

| Method | Path | Permission | Description |
| --- | --- | --- | --- |
| `GET` | `/health` | none | Liveness check |
| `POST` | `/auth/register` | none (rate limited) | Create an organization and its first admin |
| `POST` | `/auth/login` | none (rate limited) | Exchange credentials for a JWT |
| `GET` | `/me` | authenticated | Current user |
| `GET` | `/me/permissions` | authenticated | Current user's permission codes |
| `POST` | `/users` | `user:manage` | Create a user with a role |
| `GET` | `/departments` | `department:read` | List departments |
| `POST` | `/departments` | `department:write` | Create a department |
| `GET` | `/employees` | `employee:read` | List employees |
| `POST` | `/employees` | `employee:write` | Create an employee |
| `GET` | `/audit-logs` | `audit:read` | List audit events |
| `GET` | `/intel/summary` | `intel:read` | Workspace analytics summary |
| `GET` / `POST` | `/intel/metrics` | `intel:read` / `intel:write` | List or create metrics |
| `GET` / `POST` | `/intel/nodes` | `intel:read` / `intel:write` | List or create knowledge entities |
| `GET` / `POST` | `/flow/projects` | `flow:read` / `flow:write` | List or create projects |
| `GET` / `POST` | `/flow/tasks` | `flow:read` / `flow:write` | List or create tasks |
| `GET` / `POST` | `/flow/approvals` | `flow:read` / `flow:write` | List or create approvals |
| `GET` / `POST` | `/guard/risks` | `guard:read` / `guard:write` | List or create risks |
| `GET` / `POST` | `/guard/findings` | `guard:read` / `guard:write` | List or create findings |
| `GET` / `POST` | `/guard/policies` | `guard:read` / `guard:write` | List or create policies |
| `GET` / `POST` | `/nexus/integrations` | `nexus:read` / `nexus:write` | List or create integrations |
| `GET` / `POST` | `/nexus/webhooks` | `nexus:read` / `nexus:write` | List or create webhooks |
| `GET` / `POST` | `/nexus/api-keys` | `nexus:read` / `nexus:write` | List or create API keys |

---

## 7. Getting started

### Option A: run locally

**Requirements:** Go 1.22+, Node.js 22+, PostgreSQL 16.

```sh
# 1. Database
createuser -P fourarms
createdb -O fourarms fourarms

# 2. API (http://localhost:8080)
cd go-backend
export FOURARMS_JWT_SECRET="replace-with-a-private-secret-at-least-32-characters"
export FOURARMS_DATABASE_URL="postgres://fourarms:YOUR_PASSWORD@localhost:5432/fourarms?sslmode=disable"
go run ./cmd/server

# 3. Frontend (http://localhost:5173), in a second terminal
cd frontend
npm install
npm run dev
```

On Windows PowerShell, set variables with `$env:FOURARMS_JWT_SECRET = "..."`. Vite proxies `/api` and `/health` to the Go server.

### Option B: Docker Compose

```sh
cp .env.example .env      # replace the JWT secret with a private value
docker compose up --build
```

Open <http://localhost:8081>. Compose starts PostgreSQL, the Go API and the Nginx-served frontend.

> Docker Compose and both Dockerfiles have been executed and the web/API stack smoke-tested; see [PROJECT_STATUS.md](PROJECT_STATUS.md).

## 8. Cloud deployment (Vercel + Render + Neon)

This setup deploys the Vite SPA to Vercel, the Go API to Render, and PostgreSQL to Neon. Deploy the database first, then the API, then the frontend.

### 1. Create the Neon database

Create a Neon project and copy its **pooled** connection string. Keep the `sslmode=require` query parameter. The API applies the embedded migrations automatically on startup; do not run the migrations separately.

### 2. Deploy the API to Render

Create a Render service from the repository's `render.yaml` Blueprint (`New` → `Blueprint`) or create a Web Service manually with:

| Setting | Value |
| --- | --- |
| Root Directory | `go-backend` |
| Runtime | Docker |
| Dockerfile | `Dockerfile` |
| Health Check Path | `/health` |

If creating the service manually, add these environment variables. The Blueprint generates the JWT secret and prompts for the database URL. Never commit either secret.

| Variable | Value |
| --- | --- |
| `FOURARMS_DATABASE_URL` | Neon pooled connection string |
| `FOURARMS_JWT_SECRET` | Private random value, at least 32 characters |
| `FOURARMS_AUTH_RATE_PER_MINUTE` | Optional; defaults to `20` |
| `FOURARMS_CORS_ORIGIN` | Set after Vercel deploys; exact production origin, e.g. `https://fourarms.vercel.app` |

Render supplies `PORT` automatically. After deployment, open `https://YOUR-RENDER-SERVICE.onrender.com/health` and confirm it returns `{"status":"ok"}`.

### 3. Deploy the frontend to Vercel

Import the same GitHub repository into Vercel and set **Root Directory** to `frontend`. Use build command `npm run build` and output directory `dist`. The checked-in `vercel.json` sends browser-history routes to `index.html`.

Set this Vercel **Production** environment variable to the public Render service origin, with no trailing slash:

| Variable | Example |
| --- | --- |
| `VITE_API_BASE_URL` | `https://YOUR-RENDER-SERVICE.onrender.com` |

Deploy or redeploy. Then copy the production Vercel origin into Render's `FOURARMS_CORS_ORIGIN` and redeploy the Render service. Use a stable production URL or custom domain; preview deployment origins are different and will not match this CORS setting.

### 4. Verify the deployment

Open the Vercel production URL, register a new organization, sign in, and create a department. The first Render request can be slow on plans that spin down when idle. Do not use this MVP with sensitive production data without first reviewing [docs/SECURITY.md](docs/SECURITY.md) and [PROJECT_STATUS.md](PROJECT_STATUS.md).

---

### Configuration

| Variable | Required | Description |
| --- | --- | --- |
| `FOURARMS_JWT_SECRET` | yes | Signing secret, at least 32 characters |
| `FOURARMS_DATABASE_URL` | yes | PostgreSQL connection string |
| `FOURARMS_AUTH_RATE_PER_MINUTE` | no | Register/login rate limit |
| `FOURARMS_CORS_ORIGIN` | no | Only if the browser calls the API from another origin |

---

## 10. Testing

```sh
# Frontend
cd frontend && npm test && npm run build

# Backend (needs a dedicated, disposable test database)
cd go-backend
export FOURARMS_TEST_DATABASE_URL="postgres://fourarms:YOUR_PASSWORD@localhost:5432/fourarms_test?sslmode=disable"
go vet ./... && go test -race ./...
```

> **Warning:** backend tests drop and recreate the `public` schema of the configured test database. Never point `FOURARMS_TEST_DATABASE_URL` at data you need.

The backend suite covers tenant isolation (including database-level foreign keys), RBAC, privilege-escalation attempts, uniform login errors, append-only audit, deactivated-user tokens, rate limiting and JWT/password unit tests.

---

## 11. Security

- Never commit `.env` or real secrets; use a unique, high-entropy JWT secret outside local development.
- The token is stored in `sessionStorage`; serve with a strict CSP (see `frontend/nginx.conf`). Moving to httpOnly cookies with CSRF protection is the recommended next hardening step.
- Not yet implemented: MFA, refresh tokens, password reset, email verification, account lockout, Row-Level Security.
- The rate limiter is in-memory and per instance.
- Not independently security-reviewed; no compliance claims are made.

Details: [docs/SECURITY.md](docs/SECURITY.md).

---

## 12. Roadmap

- [x] **Phase 1:** identity, organizations, RBAC, departments, employees, audit
- [x] **Phase 2:** department and employee update/delete, teams, invitations, notifications
- [x] **INTEL:** workspace analytics, metrics and knowledge entities
- [x] **FLOW:** projects, tasks and approvals
- [x] **GUARD:** risks, findings and policies
- [x] **NEXUS:** integrations, webhooks and API keys
- [ ] INTEL production features: AI analyst, advanced analytics and knowledge graph edges
- [ ] FLOW production features: workflow automation and approval state transitions
- [ ] GUARD production features: continuous monitoring and compliance automation
- [ ] NEXUS production features: integration execution, webhook delivery and API-key authentication
- [ ] End-to-end tests (register → create department → audit visible)
- [ ] Enterprise readiness: MFA, SSO, billing, observability

---

<div align="center"><sub>Four Arms · Understand. Execute. Protect. Connect.</sub></div>
