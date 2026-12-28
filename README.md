# Moondune

Sistema de vigilancia orbital en tiempo real (*Space Situational Awareness*) y detección de conjunciones espaciales. Propaga catálogos reales de satélites, restos de cohetes y basura espacial en memoria a `1 Hz` mediante el modelo **SGP4**, detecta aproximaciones peligrosas en tiempo promedio $O(N)$ con una cuadrícula espacial 3D, persiste el ciclo de vida de alertas en **PostgreSQL** y transmite telemetría vectorial continua por **Server-Sent Events (SSE)** hacia un HUD táctico WebGL construido con **Next.js** y **Three.js**.

---

## Arquitectura y Principios de Diseño

1. **Propiedad única de la base de datos:** El backend en **Go** es el único proceso con acceso a PostgreSQL (`pgx/v5` + `sqlc`). Next.js opera únicamente como interfaz cliente desacoplada consumiendo REST y SSE.
2. **Separación estricta entre estado efímero y estado persistente:**
   - **En memoria (RAM):** Vectores de posición/velocidad ECI a `1 Hz`, predicciones de trayectoria y caché de pares activos (`activeByPair`). Los ticks por segundo **no** se escriben en disco.
   - **En PostgreSQL:** Catálogo orbital (`satellites`), alertas deduplicadas (`conjunction_alerts`) y bitácora de auditoría (`alert_audit_logs`).
3. **Ingesta *offline-first*:** Los elementos orbitales (TLE) se obtienen de CelesTrak al iniciar y cada 6 horas (`stations`, `visual`, `iridium-33-debris`, `cosmos-2251-debris`), con respaldo determinista en [`backend/data/seed_tle.txt`](backend/data/seed_tle.txt) (2,562 líneas) para operar sin conexión.

```text
+-----------------------+        1Hz SGP4         +---------------------------+
| CelesTrak /           | ----------------------> | Propagator Engine (RAM)   |
| data/seed_tle.txt     |   refresh cada 6h       | Double-buffer + RWMutex   |
+-----------------------+                         +-------------+-------------+
                                                                |
                                                         Snapshot 1Hz
                                                                v
+-----------------------+   Upsert + Audit Tx     +---------------------------+
| PostgreSQL            | <---------------------- | Spatial Hash Grid (25 km) |
| pgxpool + sqlc        |   (throttle + auto-res) | + Conjunction Detector    |
+-----------+-----------+                         +-------------+-------------+
            |                                                   |
     REST API (/api/v1)                                   SSE Hub (non-blocking)
            |                                                   |
            v                                                   v
+-----------------------------------------------------------------------------+
| Frontend (Next.js 16 + TypeScript + Three.js InstancedMesh)                 |
| HUD Táctico 100vw/100vh · Globo GMST · Trayectorias ECI · Alertas EN VIVO   |
+-----------------------------------------------------------------------------+
```

---

## Stack Tecnológico

### Backend (`backend/`)
- **Lenguaje y Runtime:** Go `1.27.5` (`net/http` estándar con enrutamiento por método/path de Go 1.22+).
- **Persistencia:** PostgreSQL con [`jackc/pgx/v5`](https://github.com/jackc/pgx) (`pgxpool`), migraciones en SQL plano y código Go tipado autogenerado con **`sqlc`**.
- **Astrodinámica:** [`github.com/akhenakh/sgp4`](https://github.com/akhenakh/sgp4) (implementación SGP4 en Go puro sin dependencias CGO).
- **Streaming:** Hub SSE propio basado en canales Go (`chan []byte` con buffer acotado y envíos no bloqueantes).

### Frontend (`frontend/`)
- **Framework:** Next.js `16.5.3` (App Router, Turbopack), React `19.3.1`, TypeScript `5.x`, Tailwind CSS `4.x`.
- **Renderizado 3D:** `three` (`0.188.0`) puro con `THREE.InstancedMesh` (`DynamicDrawUsage`), `THREE.LineSegments`, `THREE.Raycaster` y `OrbitControls` cargado con `next/dynamic(..., { ssr: false })`.
- **Cartografía offline:** Contorno simplificado Natural Earth 110m (177 polígonos) en [`frontend/public/world-countries.json`](frontend/public/world-countries.json) (~168 KB) para trazado vectorial y geocodificación inversa *point-in-polygon* en memoria.

---

## Detalles de Implementación Técnica

### 1. Motor de Propagación 1Hz (`internal/propagator/engine.go`)
- **Doble buffer sin contención:** Cada tick calcula las posiciones ECI `(X, Y, Z)` y velocidades `(VX, VY, VZ)` en un nuevo slice fuera del bloqueo de escritura. El `sync.RWMutex` solo toma `Lock()` durante el intercambio de referencia del `Snapshot`, permitiendo lecturas concurrentes mediante `RLock()`.
- **Predicción orbital (`PredictOrbit`):** Calcula el período orbital real a partir de `MeanMotion` ($T = 1440 / n$ minutos) y propaga 90 pasos discretos desde el instante actual para dibujar la órbita completa en el cliente.

### 2. Filtro Espacial 3D y Detección de Conjunciones (`internal/conjunction/`)
- **Spatial Hash Grid (`grid.go`):** Para evitar una evaluación cuadrática $O(N^2)$, el espacio ECI se particiona en celdas cúbicas de `25 km` (`cellSizeKm`). Cada objeto evalúa únicamente su celda y las 26 celdas vecinas ($3^3$), evaluando pares con índice `j > i` para no duplicar comparaciones.
- **Filtro de módulos acoplados (`isDockedPair`):** Ignora pares separados por menos de `2.0 km` con velocidad relativa inferior a `0.05 km/s` (evita falsos positivos entre módulos acoplados de la misma estación, como `ISS (ZARYA)` + `POISK` / `NAUKA`).
- **Throttling y auto-resolución (`detector.go`):**
  - Mantiene una caché `activeByPair` para escribir a PostgreSQL únicamente al crearse una alerta nueva, al reducirse `min_distance_km` en más de `0.05 km` o en un *heartbeat* cada `10s`.
  - Cuando un par activo se separa por encima del umbral (`10.0 km`), el detector transiciona la alerta automáticamente a `resolved` y registra `auto_resolved` en `alert_audit_logs`.
- **Modo Demo protegido:** `InjectDemo` desplaza temporalmente en memoria una copia del snapshot para acercar dos satélites separados a `distance_km` durante `duration_sec` sin mutar el estado del propagador ni alterar la lógica del detector.

### 3. Esquema PostgreSQL e Invariantes (`backend/db/migrations/001_init.sql`)
- **`satellites`:** Catálogo indexado por `norad_id` (`INTEGER PRIMARY KEY`), actualizado mediante transacciones SQL en batch (`SyncToDB`).
- **`conjunction_alerts`:**
  - `CONSTRAINT chk_canonical_pair CHECK (sat_a_norad_id < sat_b_norad_id)` garantiza orden canónico por par.
  - Índice parcial único `uq_active_conjunction_pair ON (sat_a_norad_id, sat_b_norad_id) WHERE status IN ('open', 'acked')` impide duplicar alertas activas entre ticks sucesivos, incluso tras un `ACK`.
- **`alert_audit_logs`:** Registro cronológico inmutable de transiciones (`created`, `demo_injected`, `acked`, `resolved`, `auto_resolved`).

### 4. Protocolo SSE y Renderizado WebGL a 60 FPS
- **Compresión de payload (`internal/sse/hub.go`):** Cada segundo se emite un evento `event: tick` con tuplas posicionales compactas `[norad_id, x_km, y_km, z_km, type_code]` (`0=PAYLOAD`, `1=DEBRIS`, `2=ROCKET_BODY`, `3=UNKNOWN`), evitando repetir metadatos textuales por tick.
- **Desacoplamiento React / WebGL (`useOrbitalStream.ts` + `OrbitCanvas.tsx`):** El hook almacena el frame completo en un `useRef` para que el loop `requestAnimationFrame` actualice la matriz de instancias (`satMesh.instanceMatrix`) en una sola llamada de dibujo GPU, mientras React solo actualiza estado liviano (contadores, reloj UTC y alertas).
- **Alineación ECI ↔ Tierra:** El globo rota en tiempo real según el Tiempo Sidéreo Medio de Greenwich (**GMST**), y `eciToLatLon` proyecta el vector ECI sobre los polígonos terrestres para determinar el país sobrevolado o el océano y país más cercano.

---

## Contratos de API (`/api/v1`)

| Método | Endpoint | Descripción |
| :--- | :--- | :--- |
| `GET` | `/api/v1/health` | Estado de PostgreSQL (`pgxpool.Ping`), objetos cargados y último tick |
| `GET` | `/api/v1/satellites` | Catálogo paginado (`?limit=2000&offset=0`, máx. 5000) |
| `GET` | `/api/v1/satellites/{noradId}` | Metadatos TLE y clasificación de un objeto |
| `GET` | `/api/v1/satellites/{noradId}/orbit` | Trayectoria predicha de 1 período orbital (`90` pasos ECI en km) |
| `GET` | `/api/v1/alerts` | Listado de alertas (`?status=open\|acked\|resolved&limit=50`) |
| `PATCH` | `/api/v1/alerts/{id}` | Transición de estado (`acked` \| `resolved`) + inserción en auditoría |
| `GET` | `/api/v1/alerts/{id}/audit` | Bitácora cronológica de eventos de una alerta |
| `POST` | `/api/v1/demo/conjunction` | Inyección controlada de cruce (requiere `ENABLE_DEMO_MODE=true` y header `X-Demo-Token`) |
| `GET` | `/api/v1/stream` | Stream SSE `1 Hz` (`event: tick`) con coordenadas y pares en conjunción |

---

## Estructura del Monorepo

```text
moondune/
├── README.md
├── backend/
│   ├── .env.example
│   ├── go.mod
│   ├── sqlc.yaml
│   ├── cmd/server/main.go
│   ├── data/seed_tle.txt
│   ├── db/
│   │   ├── migrations/001_init.sql
│   │   ├── queries/{satellites,alerts,audit}.sql
│   │   └── sqlc/
│   └── internal/
│       ├── api/{router,handlers_health,handlers_satellites,handlers_alerts,handlers_demo,handlers_stream}.go
│       ├── config/config.go
│       ├── conjunction/{grid,detector}.go
│       ├── propagator/engine.go
│       ├── sse/hub.go
│       └── tle/loader.go
└── frontend/
    ├── .env.local.example
    ├── package.json
    ├── public/world-countries.json
    └── src/
        ├── app/{layout.tsx,page.tsx,globals.css}
        ├── hooks/useOrbitalStream.ts
        ├── lib/{api,coords,geo,i18n,types}.ts
        └── components/{HudPanel,StatusBar,OrbitViewer,OrbitCanvas,SatelliteDrawer,AlertsPanel,DemoButton,TelemetryShell}.tsx
```

---

## Ejecución Local y Verificación

### Requisitos previos
- **Go** `1.22+` (probado en `1.27.5`)
- **PostgreSQL** local (pgAdmin 4 o CLI)
- **Node.js** `20+` y **pnpm** (probado en Node `24.15.0` y pnpm `11.1.1`)
- **sqlc** *(opcional, solo si modificas consultas SQL)*

### 1. Base de datos y Backend (`backend/`)
1. Crea una base de datos `moondune` en PostgreSQL y ejecuta [`backend/db/migrations/001_init.sql`](backend/db/migrations/001_init.sql).
2. Copia `backend/.env.example` a `backend/.env` y configura tus variables:
   ```env
   PORT=8080
   DATABASE_URL=postgres://postgres:TU_CONTRASEÑA@localhost:5432/moondune?sslmode=disable
   DEMO_TOKEN=dev-secret
   ENABLE_DEMO_MODE=true
   ```
3. Ejecuta pruebas unitarias, compilación y servidor:
   ```powershell
   cd backend
   go test -v ./...
   go build ./...
   go run ./cmd/server
   ```

### 2. Frontend (`frontend/`)
1. Copia `frontend/.env.local.example` a `frontend/.env.local` (`NEXT_PUBLIC_API_URL=http://localhost:8080`).
2. Instala dependencias, valida lint/build y levanta el servidor de desarrollo:
   ```powershell
   cd frontend
   pnpm install
   pnpm run lint
   pnpm run build
   pnpm dev
   ```
3. Abre `http://localhost:3000`.
