# API and Integrations — WasteWise: Smart Waste Management (U06)

**Verification Status:** `IMPLEMENTED AND VERIFIED`

## 1. API Architecture
JSON-over-HTTP REST API serving the frontend application and automated test clients.

## 2. Detected Endpoints
- `HTTP GET /api/v1/health`
- `HTTP GET /api/v1/bins`
- `HTTP POST /api/v1/bins/report`
- `HTTP POST /api/v1/bins/{id}/collect`
- `HTTP POST /api/v1/routes/plan`
- `HTTP GET /api/v1/missed-pickups`
- `HTTP POST /api/v1/missed-pickups`
- `HTTP GET /api/v1/analytics`

## 3. Validation & Error Responses
- Malformed JSON or missing required parameters return `400 Bad Request` or `422 Unprocessable Entity`.
- Missing resources return `404 Not Found`.
