# System Architecture — WasteWise: Smart Waste Management (U06)

**Verification Status:** `IMPLEMENTED AND VERIFIED`

## 1. Architectural Style
WasteWise: Smart Waste Management follows a decoupled client-server architecture with a dedicated API backend, persistent datastore(s), and an interactive frontend client.

## 2. High-Level Architecture Diagram
```mermaid
flowchart LR
    User["User / Operator"] --> UI["Frontend Client (@sveltejs/adapter-auto, @sveltejs/kit, @sveltejs/vite-plugin-svelte)"]
    UI -->|HTTP / JSON| API["Backend Service (github.com/cespare/xxhash/v2, github.com/dgryski/go-rendezvous, github.com/jackc/pgpassfile)"]
    API --> DB["Data Store (nats:2.10-alpine, postgis/postgis:16-3.4-alpine, redis:7-alpine)"]
```

## 3. Component Responsibilities
- **Frontend:** Located in `frontend/src/routes/+page.svelte`, handles user workflows, forms, and live API state rendering.
- **Backend API:** Exposes REST/HTTP endpoints (8 detected) and executes domain logic.
- **Database & Infrastructure:** Provisioned via `docker-compose.yml` (nats:2.10-alpine, postgis/postgis:16-3.4-alpine, redis:7-alpine).

## 4. Error Handling & Recovery
- Input validation errors return HTTP `400` / `422` JSON responses.
- Database schema initialization is idempotent on startup or migration execution.
