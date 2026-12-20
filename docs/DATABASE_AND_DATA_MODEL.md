# Database and Data Model — WasteWise: Smart Waste Management (U06)

**Verification Status:** `IMPLEMENTED AND VERIFIED`

## 1. Database Technology
- Infrastructure images: nats:2.10-alpine, postgis/postgis:16-3.4-alpine, redis:7-alpine

## 2. Detected Entities / Tables
- `bins`
- `collection_logs`
- `missed_pickups`

## 3. Entity Relationship Diagram
```mermaid
erDiagram
    bins {
        int id PK
    }
    collection_logs {
        int id PK
    }
    missed_pickups {
        int id PK
    }
```

## 4. Migrations & Seed Data
- Schema creation and seed data are executed during service startup or via project migration commands documented in `DEVELOPMENT_AND_SETUP.md`.
