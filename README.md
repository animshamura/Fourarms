# Four Arms

Four Arms is an early-stage organization operations platform. Its current foundation brings organization accounts, role-based access, department and employee records, and audit history together in one web workspace.

> **Project status:** foundation release; not production ready. See [PROJECT_STATUS.md](PROJECT_STATUS.md) for verified scope and known gaps.

## Contents

- [Project overview](#project-overview)
- [Demo screenshots](#demo-screenshots)
- [System architecture](#system-architecture)
- [Project index](#project-index)
- [Run locally](#run-locally)
- [Run with Docker Compose](#run-with-docker-compose)
- [Tests](#tests)
- [Security notes](#security-notes)

## Project overview

The app is a React and TypeScript single-page application backed by a Go HTTP API and PostgreSQL. It currently supports:

- Organization registration and sign-in
- Server-enforced roles and permissions
- Department and employee records
- Append-only audit history for recorded actions
- Tenant-scoped data access

The AI operating-intelligence modules (INTEL, FLOW, GUARD, and NEXUS) are not implemented yet. This repository is a foundation, not a finished enterprise platform.

## Demo screenshots

Screenshots below were captured from the running application using an isolated demo workspace and fictional sample data.

<table>
  <tr>
    <th>1. Sign in · desktop</th>
    <th>2. Create workspace · desktop</th>
  </tr>
  <tr>
    <td><img src="docs/screenshots/01-login-desktop.png" width="100%" alt="Four Arms sign-in page on desktop"></td>
    <td><img src="docs/screenshots/02-register-desktop.png" width="100%" alt="Four Arms organization registration page on desktop"></td>
  </tr>
  <tr>
    <th>3. Workspace overview · desktop</th>
    <th>4. Departments · desktop</th>
  </tr>
  <tr>
    <td><img src="docs/screenshots/03-dashboard-overview.png" width="100%" alt="Four Arms dashboard overview"></td>
    <td><img src="docs/screenshots/04-departments.png" width="100%" alt="Four Arms departments page with sample departments"></td>
  </tr>
  <tr>
    <th>5. Employees · desktop</th>
    <th>6. Audit history · desktop</th>
  </tr>
  <tr>
    <td><img src="docs/screenshots/05-employees.png" width="100%" alt="Four Arms employee list with fictional demo employees"></td>
    <td><img src="docs/screenshots/06-audit-log.png" width="100%" alt="Four Arms audit log with demo events"></td>
  </tr>
  <tr>
    <th>7. Sign in · mobile</th>
    <th>8. Create workspace · mobile</th>
  </tr>
  <tr>
    <td><img src="docs/screenshots/07-login-mobile.png" width="100%" alt="Four Arms mobile sign-in page"></td>
    <td><img src="docs/screenshots/08-register-mobile.png" width="100%" alt="Four Arms mobile organization registration page"></td>
  </tr>
  <tr>
    <th>9. Workspace overview · mobile</th>
    <th>10. Employees · mobile</th>
  </tr>
  <tr>
    <td><img src="docs/screenshots/09-dashboard-mobile.png" width="100%" alt="Four Arms mobile dashboard"></td>
    <td><img src="docs/screenshots/10-employees-mobile.png" width="100%" alt="Four Arms employee list on mobile"></td>
  </tr>
</table>

## System architecture

Four Arms is a modular monolith: one Go API service, one PostgreSQL database, and one React SPA. In development, Vite proxies `/api` requests to Go; in the Docker setup, Nginx serves the built SPA and proxies `/api` to the API container.

```mermaid
flowchart LR
    U[User browser] --> SPA[React + TypeScript SPA]
    SPA -->|/api/v1 requests| PROXY[Vite dev proxy<br/>or Nginx production proxy]
    PROXY --> API[Go HTTP API]
    API --> AUTH[JWT authentication<br/>and server-side RBAC]
    AUTH --> HANDLERS[Organization, people<br/>and audit handlers]
    HANDLERS --> DB[(PostgreSQL)]
    API -. startup migrations .-> MIG[Embedded SQL migrations]
    MIG --> DB
```

### Data and access model

- Organization-owned records are scoped to their organization.
- The API validates the bearer token and permissions on protected requests.
- The UI hides navigation entries based on permissions; the server remains the authority.
- SQL migrations run automatically when the Go API starts.
- Audit entries are written with the associated operation and are append-only.

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for tenancy and security details.

## Project index

| Path | Purpose |
| --- | --- |
| `frontend/src/` | React pages, auth state, API client, navigation, and styles |
| `frontend/src/pages/` | Login, registration, dashboard, departments, employees, and audit views |
| `go-backend/cmd/server/` | API executable entry point |
| `go-backend/internal/app/` | HTTP handlers, middleware, and route wiring |
| `go-backend/internal/auth/` | Password hashing and JWT operations |
| `go-backend/internal/db/` | PostgreSQL connection and embedded SQL migrations |
| `docs/ARCHITECTURE.md` | Architecture and tenancy/security model |
| `docs/SECURITY.md` | Security notes and operating guidance |
| `docs/screenshots/` | Ten README demo screenshots |
| `docker-compose.yml` | PostgreSQL, API, and web service definitions |
| `PROJECT_STATUS.md` | Verified implementation status and outstanding work |

## Run locally

Requirements: PostgreSQL, Go, and Node.js/npm.

1. Create a local PostgreSQL role and database:

   ```sh
   createuser -P fourarms
   createdb -O fourarms fourarms
   ```

2. Start the API from `go-backend`. Set a private JWT secret of at least 32 characters and the database URL:

   ```powershell
   $env:FOURARMS_JWT_SECRET = "replace-with-a-private-secret-at-least-32-characters"
   $env:FOURARMS_DATABASE_URL = "postgres://fourarms:YOUR_PASSWORD@localhost:5432/fourarms?sslmode=disable"
   go run ./cmd/server
   ```

   The API listens on `http://localhost:8080`.

3. In a separate terminal, start the frontend:

   ```sh
   cd frontend
   npm install
   npm run dev
   ```

   Open `http://localhost:5173`. Vite proxies API and health requests to the local Go server.

## Run with Docker Compose

Copy `.env.example` to `.env`, replace the JWT secret with a private value, then run:

```sh
docker compose up --build
```

Open `http://localhost:8081`. The compose setup starts PostgreSQL, the Go API, and the Nginx-served frontend.

## Tests

Frontend:

```sh
cd frontend
npm test
npm run build
```

Backend tests require a dedicated PostgreSQL test database:

```powershell
cd go-backend
$env:FOURARMS_TEST_DATABASE_URL = "postgres://fourarms:YOUR_PASSWORD@localhost:5432/fourarms_test?sslmode=disable"
go test -race ./...
```

> **Warning:** backend tests drop and recreate the `public` schema of the configured test database. Never point `FOURARMS_TEST_DATABASE_URL` at a database containing data you need.

## Security notes

- Do not commit `.env` or real secrets.
- Use a unique, high-entropy JWT secret outside local development.
- Review [docs/SECURITY.md](docs/SECURITY.md) before exposing the service.
- The project is not production ready; consult [PROJECT_STATUS.md](PROJECT_STATUS.md) for unimplemented security and operational work.
