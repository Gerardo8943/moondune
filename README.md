# Moondune

**Moondune** is a real-time orbital tracking and conjunction-detection platform. It propagates Earth-orbiting satellites and space debris in memory every second, detects close approaches using a 3D spatial hash grid, persists lifecycle alerts in PostgreSQL, and streams live orbital state to an interactive 3D viewer.

---

## Project Goal

1. **Visualize orbital objects in real time** without hammering external TLE/OMM providers every second.
2. **Detect potential conjunctions (close approaches)** efficiently in memory ($O(N)$ average via a 3D spatial grid instead of naive $O(N^2)$ pairwise checks).
3. **Maintain clean persistence boundaries:** per-second coordinates stay in memory and stream over SSE, while PostgreSQL stores only the satellite catalog, deduplicated conjunction alerts (`open`, `acked`, `resolved`), and audit logs.
4. **Provide a protected demo mode** to trigger synthetic close approaches on demand for live walkthroughs and interviews.

---

## Tech Stack & Architecture

- **Backend (Single DB Owner):** Go (`net/http`), `pgx/v5`, `sqlc` (type-safe code generated from plain SQL)
- **Orbital Propagation:** `github.com/akhenakh/sgp4` (pure Go SGP4 propagator with offline `seed_tle.txt` fallback + periodic refresh)
- **Database:** PostgreSQL with plain SQL migrations, partial unique indexes (`WHERE status IN ('open', 'acked')`), and canonical pair constraints (`sat_a_norad_id < sat_b_norad_id`)
- **Live Transport (Planned in Phase 3):** Server-Sent Events (SSE) fan-out hub
- **Frontend (Planned in Phase 3–4):** Next.js (App Router) + TypeScript + pure `three` (`InstancedMesh` + `OrbitControls`) for single-draw-call 3D rendering

---

## Implementation Phases

### Phase 1 — Database, `sqlc`, Healthcheck & Offline-First TLE Catalog *(Completed)*
- PostgreSQL schema (`satellites`, `conjunction_alerts`, `alert_audit_logs`) and `sqlc` query generation (`pgx/v5`).
- `pgxpool` connection setup, environment configuration, and `GET /api/v1/health`.
- Offline-first TLE loader (`backend/data/seed_tle.txt` fallback + 6h CelesTrak refresh) and catalog endpoints (`GET /api/v1/satellites`, `GET /api/v1/satellites/{noradId}`).

### Phase 2 — 1Hz Propagation Engine, Spatial Grid & Protected Demo Mode *(Completed)*
- **1Hz SGP4 Engine:** Background goroutine computing ECI coordinates every second into double-buffered snapshots protected by `sync.RWMutex`.
- **3D Spatial Hash Grid:** Divides ECI space into cubic cells (`25 km`) and inspects only neighboring cells to flag pairs within `10 km`, persisting deduplicated alerts and audit entries.
- **Alerts & Demo API:**
  - `GET /api/v1/alerts?status=open|acked|resolved`
  - `PATCH /api/v1/alerts/{id}` (lifecycle transitions + audit log)
  - `GET /api/v1/alerts/{id}/audit`
  - `POST /api/v1/demo/conjunction` (protected by `ENABLE_DEMO_MODE` + `X-Demo-Token`)

### Phase 3 — SSE Streaming & Next.js Shell *(Next)*
- Go SSE hub (`GET /api/v1/stream`) pushing compact 1Hz coordinate tuples and active conjunction pairs.
- Next.js App Router scaffold + `useOrbitalStream` hook (`EventSource` + ref-buffered ticks).

### Phase 4 — 3D Orbital Viewer, Alerts UI & Optional Packaging *(Upcoming)*
- Non-SSR Three.js `InstancedMesh` Earth & satellite canvas with raycast selection and highlighted conjunction pairs.
- Live alerts drawer (`Ack` / `Resolve`), audit history, and protected demo trigger button.
- Optional `docker-compose.yml` for single-command demo packaging.

---

## Local Development (Backend)

### Prerequisites
- Go 1.22+
- PostgreSQL (local via pgAdmin 4 or CLI)
- `sqlc` (if regenerating SQL bindings)

### Setup
1. Create a PostgreSQL database named `moondune` and apply `backend/db/migrations/001_init.sql`.
2. Copy `backend/.env.example` to `backend/.env` and set your `DATABASE_URL` and `DEMO_TOKEN`.
3. Run tests and start the server from `backend/`:
   ```powershell
   go test ./...
   go run ./cmd/server
   ```
