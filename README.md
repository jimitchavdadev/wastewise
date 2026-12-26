# WasteWise — Smart Waste Management Platform

![Go](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go&logoColor=white)
![SvelteKit](https://img.shields.io/badge/SvelteKit-Svelte%205-FF3E00?logo=svelte&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL%20%2B%20PostGIS-16-4169E1?logo=postgresql&logoColor=white)
![Redis](https://img.shields.io/badge/Redis-7-DC382D?logo=redis&logoColor=white)
![NATS](https://img.shields.io/badge/NATS-2.10-27AAE1)

WasteWise is a municipal smart-waste operations platform built with Go (`net/http`, `pgx/v5`) and SvelteKit (Svelte 5 runes). It tracks smart bin fill telemetry, computes nearest-neighbor collection routes using Haversine distance, atomically verifies bin collections, logs and resolves missed pickups, and calculates recycling diversion analytics.

## Table of Contents

- [Real-World Problem & Value Proposition](#real-world-problem--value-proposition)
- [Key Capabilities](#key-capabilities)
- [Application Screenshots](#application-screenshots)
- [Technology Stack](#technology-stack)
- [System Architecture](#system-architecture)
- [Major Workflows](#major-workflows)
- [Database & Data Model](#database--data-model)
- [API Overview](#api-overview)
- [Security & Data Integrity](#security--data-integrity)
- [Project Structure](#project-structure)
- [Local Setup & Running](#local-setup--running)
- [Automated Tests & Verification](#automated-tests--verification)
- [Limitations & Roadmap](#limitations--roadmap)
- [Documentation Index](#documentation-index)

## Real-World Problem & Value Proposition

Fixed-schedule waste collection wastes fuel on half-empty bins while overflowing high-traffic bins go unserviced. WasteWise prioritizes bins at `>= 75%` fill, sequences collection stops from the municipal depot, prevents duplicate empty-bin collections via database row locking, and tracks recycling diversion rates.

## Key Capabilities

- **Smart Bin Fill Telemetry**: View bins by fill level (`NOMINAL`, `PICKUP_DUE`, `OVERFLOW_RISK`) and update fill percentages (`0–100%`).
- **Route Optimization**: Nearest-neighbor Haversine optimizer (`internal/routing/optimizer.go`) selects bins needing pickup and caches the latest plan in Redis.
- **Atomic Collection Verification**: `POST /api/v1/bins/{id}/collect` uses `SELECT ... FOR UPDATE` inside a PostgreSQL transaction, rejects already-empty bins (`409 Conflict`), logs weight, and publishes to NATS (`wastewise.collections`).
- **Missed Pickup Workflow**: Create missed-pickup reports tied to existing bins (FK + non-empty notes) and resolve open reports.
- **Recycling Diversion Analytics**: Live KPIs for diversion rate (`%`), total collected (`kg`), and open missed pickups.

## Application Screenshots

| Desktop Operations Dashboard | Mobile Responsive View (`375px`) |
|---|---|
| ![WasteWise Desktop Dashboard](docs/assets/screenshots/dashboard.png) | ![WasteWise Mobile View](docs/assets/screenshots/mobile-dashboard.png) |

| Screenshot | What It Demonstrates | Linked Verification |
|---|---|---|
| `docs/assets/screenshots/dashboard.png` | Diversion KPIs, bin telemetry form, route planner, and missed-pickup resolve workflow | `frontend/e2e/run-e2e.mjs` (desktop `1280x800`) |
| `docs/assets/screenshots/tablet-dashboard.png` | Responsive dashboard at tablet width | `frontend/e2e/run-e2e.mjs` (tablet `768x1024`) |
| `docs/assets/screenshots/mobile-dashboard.png` | Single-column mobile layout with zero horizontal overflow | `frontend/e2e/run-e2e.mjs` (mobile `375x812`) |

## Technology Stack

- **Backend**: Go 1.24+, `net/http`, `jackc/pgx/v5`, `go-redis/v9`, `nats.go`
- **Frontend**: SvelteKit 2, Svelte 5, TypeScript, Vite, Vitest
- **Datastores & Messaging**: PostgreSQL 16 + PostGIS 3.4 (`15506`), Redis 7 (`16406`), NATS 2.10 (`14226`)

## System Architecture

```mermaid
flowchart LR
    Operator["Operator Browser (SvelteKit :13106)"] -->|HTTP / JSON| API["Go API Server (:14106)"]
    API --> PG["PostgreSQL + PostGIS (:15506)"]
    API --> Redis["Redis Route Cache (:16406)"]
    API -->|wastewise.collections| NATS["NATS Broker (:14226)"]
```

## Major Workflows

1. **Telemetry -> Route -> Collection**: Update bin fill (`POST /api/v1/bins/report`), optimize route (`POST /api/v1/routes/plan`), collect bin (`POST /api/v1/bins/{id}/collect`).
2. **Missed Pickup Lifecycle**: Report missed pickup for a valid `bin_id` (`201 Created`) and resolve it (`PATCH /api/v1/missed-pickups/{id}/resolve`).

## Database & Data Model

- `bins`: `bin_id` (PK), `zone`, `stream` (`RECYCLING`, `COMPOST`, `LANDFILL`), `fill_pct` (`CHECK 0..100`), `latitude`, `longitude`, `needs_pickup`
- `collection_logs`: `id`, `bin_id` (FK), `stream`, `weight_kg`, `collected_at`
- `missed_pickups`: `id`, `bin_id` (FK), `zone`, `notes`, `status`, `created_at`

## API Overview

| Method | Endpoint | Purpose |
|---|---|---|
| `GET` | `/api/v1/health` | DB, Redis, and NATS health (`503` if DB down) |
| `GET` | `/api/v1/bins` | List bins ordered by fill level |
| `POST` | `/api/v1/bins/report` | Update bin fill percentage (`0..100`) |
| `POST` | `/api/v1/bins/{id}/collect` | Atomically collect bin & publish NATS event |
| `POST` | `/api/v1/routes/plan` | Compute nearest-neighbor collection route |
| `GET` / `POST` | `/api/v1/missed-pickups` | List or create missed-pickup reports |
| `PATCH` | `/api/v1/missed-pickups/{id}/resolve` | Mark an open missed pickup `RESOLVED` |
| `GET` | `/api/v1/analytics` | Diversion rate, collected kg, open missed pickups |

## Security & Data Integrity

- Parameterized SQL queries (`$1..$N`) across all `pgxpool` operations.
- CORS allowlist configured via `CORS_ORIGIN` (`http://127.0.0.1:13106,http://localhost:13106`).
- Foreign key constraints and `FOR UPDATE` row locking prevent orphaned missed pickups and double-collection races.

## Project Structure

```text
wastewise/
├── backend/
│   ├── cmd/server/          # main.go, handlers.go, db.go, main_test.go
│   └── internal/routing/    # optimizer.go, optimizer_test.go
├── frontend/
│   ├── e2e/run-e2e.mjs      # Playwright E2E suite
│   └── src/
│       ├── lib/             # waste.ts, waste.spec.ts
│       └── routes/+page.svelte
├── docs/
├── docker-compose.yml
└── docker-compose.host.yml
```

## Local Setup & Running

```bash
cp .env.example .env
docker compose -f docker-compose.yml -f docker-compose.host.yml up -d

# Backend
cd backend && go run ./cmd/server

# Frontend (new terminal)
cd frontend && npm install && npm run build && npx vite preview --port 13106 --host 127.0.0.1
```

## Automated Tests & Verification

- **Go Tests** (`cd backend && go test -v ./...`): **passed** (`TestOptimizeCollectionRouteSelectsNearestFullBins` + `TestWasteWiseLiveIntegration` against live PostGIS/Redis).
- **Frontend Vitest & Build** (`cd frontend && npm test && npm run build`): **passed** (1 unit test + SvelteKit production build).
- **Playwright E2E** (`node frontend/e2e/run-e2e.mjs`): **passed** across desktop, tablet, and mobile viewports with reload persistence and 0 console/page errors.

## Limitations & Roadmap

- Route optimization uses straight-line Haversine distance rather than OSRM road-network turn-by-turn routing.
- Authentication/RBAC is not yet implemented for operator endpoints.
- Planned: MapLibre route visualization, OSRM integration, and JWT auth.

## Documentation Index

- [Audit Report](docs/AUDIT_REPORT.md) · [Feature Verification Matrix](docs/FEATURE_VERIFICATION_MATRIX.md) · [Defect Register](docs/DEFECT_REGISTER.md)
- [E2E Test Report](docs/E2E_TEST_REPORT.md) · [Security Audit](docs/SECURITY_AUDIT.md) · [Final Quality Report](docs/FINAL_QUALITY_REPORT.md)

## License

Copyright 2026 Jimit Chavda. Licensed under the [Apache License, Version 2.0](LICENSE).
