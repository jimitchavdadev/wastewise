# Codebase Guide — WasteWise: Smart Waste Management (U06)

**Verification Status:** `IMPLEMENTED AND VERIFIED`

## 1. Directory & File Inventory
Total tracked source/config files (excluding `node_modules`, `.next`, `.git`, build caches): **25**

```text
.env
.env.example
.gitignore
CHANGELOG.md
PROJECT_STATUS.md
README.md
TESTING.md
docker-compose.host.yml
docker-compose.yml
backend/go.mod
backend/go.sum
backend/wastewise-api
backend/cmd/server/main.go
backend/cmd/server/main_test.go
backend/internal/routing/optimizer.go
backend/internal/routing/optimizer_test.go
frontend/package-lock.json
frontend/package.json
frontend/svelte.config.js
frontend/tsconfig.json
frontend/vite.config.ts
frontend/src/app.html
frontend/src/lib/waste.spec.ts
frontend/src/lib/waste.ts
frontend/src/routes/+page.svelte
```

## 2. Entry Points & Key Files
- **Frontend entry/pages:**
- `frontend/src/routes/+page.svelte`
- **Test suites:**
- `backend/cmd/server/main_test.go`
- `backend/internal/routing/optimizer_test.go`
- `frontend/src/lib/waste.spec.ts`

## 3. Dependency Management
- **Backend packages:** github.com/cespare/xxhash/v2, github.com/dgryski/go-rendezvous, github.com/jackc/pgpassfile, github.com/jackc/pgservicefile, github.com/jackc/pgx/v5, github.com/jackc/puddle/v2, github.com/klauspost/compress, github.com/nats-io/nats.go, github.com/nats-io/nkeys, github.com/nats-io/nuid, github.com/redis/go-redis/v9, golang.org/x/crypto, golang.org/x/sync, golang.org/x/sys, golang.org/x/text
- **Frontend packages:** @sveltejs/adapter-auto, @sveltejs/kit, @sveltejs/vite-plugin-svelte, svelte, typescript, vite, vitest
