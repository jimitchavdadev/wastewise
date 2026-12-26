# Security Audit — WasteWise: Smart Waste Management

## Verified Controls & Findings
- **CORS**: Restricted via `CORS_ORIGIN` allowlist (`http://127.0.0.1:13106,http://localhost:13106`).
- **SQL Injection**: All `pgxpool` queries use positional parameters (`$1`, `$2`, ...).
- **Data Integrity**: `bins.fill_pct` has `CHECK (fill_pct >= 0 AND fill_pct <= 100)`; `collection_logs` and `missed_pickups` have FKs to `bins`.
- **Auth Scope**: No authentication/RBAC implemented (operator console).

## Operational Note
Local development secrets in `.env` are non-production placeholders and must be replaced via a secret manager before any production deployment.
