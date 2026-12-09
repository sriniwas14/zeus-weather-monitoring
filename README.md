# Zeus Monitoring

<video src="./preview.mp4" controls autoplay loop muted playsinline width="100%"></video>

Real-time IoT temperature and humidity monitoring stack built with a Go backend, TimescaleDB, Eclipse Mosquitto, a Go device simulator, and a React + MapLibre GL frontend.

## Quick Start (Live Preview)

1. **Copy the example environment file** (pre-populated with working Docker defaults):
   ```bash
   cp .env.example .env
   ```
2. **Add your CARTO API key** in `.env` (`VITE_CARTO_API_KEY=...`) if you want Carto vector basemaps (Voyager, Dark Matter, Positron). You can create a free account and get a key at **https://app.carto.com/**. *(Satellite, Topographic, and Shaded Relief terrains use Esri tiles and work even if `VITE_CARTO_API_KEY` is left empty.)*
3. **Start the entire stack** (TimescaleDB, Mosquitto, Backend, Simulator, Frontend):
   ```bash
   docker compose up --build
   ```
4. **Open the dashboard** at [http://localhost:5173](http://localhost:5173). Simulated devices (`sim-1`..`sim-5`) will connect and stream live telemetry automatically.

---

## Architecture

- **`backend/`**: Go HTTP/SSE API and MQTT ingestor persisting batched telemetry into TimescaleDB.
- **`simmulator/`**: Go Ornstein-Uhlenbeck sensor simulator publishing temperature/humidity readings over MQTT and responding to power orders.
- **`frontend/`**: React + Vite + MapLibre GL dashboard with real-time SSE updates and bounded map tile caching.
- **`mosquitto/`**: Eclipse Mosquitto MQTT broker.
- **`timescaledb`**: PostgreSQL 16 + TimescaleDB hypertable storage (via Docker).

---

## Installation

### 1. Prerequisites

- **Docker & Docker Compose** (recommended, includes TimescaleDB, Mosquitto, and `libmosquitto` C dependencies)
- For local (non-Docker) development:
  - **Go 1.26+**
  - **Node.js 22+** & **npm**
  - **`libmosquitto-dev`** and **`pkg-config`** (required by `backend` for `go-mosquitto` cgo bindings)
  - Running **TimescaleDB** and **Mosquitto** instances

### 2. Configure Environment

Copy the example environment file and adjust values as needed:

```bash
cp .env.example .env
```

### 3. Run with Docker Compose (Recommended)

**Development mode** (hot-reloading / mounted source for backend and frontend):

```bash
docker compose up --build
```

**Production mode** (compiled binaries and Nginx static frontend):

```bash
docker compose -f docker-compose.yml -f docker-compose.prod.yml up --build -d
```

Once running:
- **Frontend**: `http://localhost:5173` (or `FRONTEND_PORT`)
- **Backend API**: `http://localhost:8080` (or `BACKEND_PORT`)
- **MQTT Broker**: `tcp://localhost:1883` (WebSocket: `9001`)
- **TimescaleDB**: `localhost:5432`

### 4. Local Development (Without Full Compose)

Start the infrastructure dependencies first:

```bash
docker compose up -d timescaledb mosquitto
```

Then run each service in separate terminals:

```bash
# Backend (requires libmosquitto-dev)
cd backend
DATABASE_URL="postgres://postgres:postgres@localhost:5432/zeus?sslmode=disable" \
MQTT_BROKER="tcp://127.0.0.1:1883" \
go run ./cmd

# Simulator
cd simmulator
MQTT_BROKER="tcp://127.0.0.1:1883" \
go run ./cmd

# Frontend
cd frontend
npm ci
npm run dev
```

---

## Environment Variables

### Database & Broker (Docker Compose)

| Variable | Component | Default | Description |
| :--- | :--- | :--- | :--- |
| `POSTGRES_USER` | TimescaleDB | `postgres` | PostgreSQL superuser name. |
| `POSTGRES_PASSWORD` | TimescaleDB | `postgres` | PostgreSQL password. |
| `POSTGRES_DB` | TimescaleDB | `zeus` | Database name created on startup. |
| `POSTGRES_PORT` | TimescaleDB | `5432` | Host port mapped to container port `5432`. |
| `MQTT_PORT` | Mosquitto | `1883` | Host port mapped to MQTT TCP port `1883`. |
| `MQTT_WS_PORT` | Mosquitto | `9001` | Host port mapped to MQTT WebSocket port `9001`. |

### Backend

| Variable | Component | Default | Description |
| :--- | :--- | :--- | :--- |
| `BACKEND_PORT` | Docker Compose | `8080` | Host port mapped to backend container port `8080`. |
| `PORT` | Backend | `:8080` | HTTP server listen address inside the backend process. |
| `DATABASE_URL` | Backend | `postgres://postgres:postgres@localhost:5432/zeus?sslmode=disable` | PostgreSQL/TimescaleDB connection string (`.env.example` sets host `timescaledb` for Docker). |
| `DB_MAX_CONNS` | Backend | `20` | Maximum `pgxpool` database connections. |
| `MQTT_BROKER` | Backend | `tcp://127.0.0.1:1883` | MQTT broker URL (`.env.example` sets `tcp://mosquitto:1883` for Docker). |
| `MQTT_CLIENT_ID` | Backend | `zeus-backend` | MQTT client identifier for the backend subscriber/publisher. |
| `MQTT_NAMESPACE` | Backend | `zeus` | Topic namespace prefix (`.env.example` uses `iot-assessment/zeus`). |
| `MQTT_CONNECTION_TOPIC` | Backend | `connection` | Connection/registration topic suffix. |
| `MQTT_TEMPERATURE_TOPIC` | Backend | `temperature` | Telemetry topic suffix. |
| `MQTT_ORDER_TOPIC` | Backend | `order` | Power command topic suffix. |
| `INGEST_WORKERS` | Backend | `4` | Number of concurrent ingestor worker goroutines. |
| `INGEST_QUEUE_SIZE` | Backend | `4096` | Bounded in-memory queue capacity for incoming MQTT payloads. |
| `INGEST_BATCH_SIZE` | Backend | `500` | Maximum readings per TimescaleDB batch insert. |
| `INGEST_FLUSH_INTERVAL` | Backend | `200ms` | Maximum wait before flushing a partial batch. |

### Frontend

| Variable | Component | Default | Description |
| :--- | :--- | :--- | :--- |
| `FRONTEND_PORT` | Docker Compose | `5173` | Host port mapped to frontend container (`5173` in dev, `80` in prod). |
| `VITE_API_URL` | Frontend | `http://localhost:8080` | Backend REST and SSE base URL baked into the Vite bundle. |
| `VITE_CARTO_API_KEY` | Frontend | `""` (empty) | Optional CartoDB API key appended to vector basemap style URLs. |

### Simulator

| Variable | Component | Default | Description |
| :--- | :--- | :--- | :--- |
| `MQTT_BROKER` | Simulator | `tcp://127.0.0.1:1883` | MQTT broker URL (shared with backend in `.env`). |
| `MQTT_NAMESPACE` | Simulator | `zeus` | Topic namespace prefix (must match backend). |
| `MQTT_CONNECTION_TOPIC` | Simulator | `connection` | Connection/registration topic suffix. |
| `MQTT_TEMPERATURE_TOPIC` | Simulator | `temperature` | Telemetry topic suffix. |
| `MQTT_ORDER_TOPIC` | Simulator | `order` | Power command topic suffix. |
| `SIMMIULATOR_PING_DURATION` | Simulator | `5` | Publish interval in seconds per simulated device. |
| `CONCURRENT_SIMMULATORS` | Simulator | `1` | Number of concurrent simulated devices (`sim-1`..`sim-N`, max `5`). |
| `SIMMIULATOR_DEVICE_ID` | Simulator | `""` (empty) | Custom device ID when `CONCURRENT_SIMMULATORS=1`. |
| `SIMMIULATOR_DEVICE_TYPE` | Simulator | `temperature-humidity-simulator` | `device_type` reported on registration. |
| `GEO_MIN_LAT` | Simulator | `-60.0` | Minimum latitude bound for deterministic device coordinates (`.env.example`: `8.0`). |
| `GEO_MAX_LAT` | Simulator | `70.0` | Maximum latitude bound for deterministic device coordinates (`.env.example`: `37.0`). |
| `GEO_MIN_LON` | Simulator | `-180.0` | Minimum longitude bound for deterministic device coordinates (`.env.example`: `68.0`). |
| `GEO_MAX_LON` | Simulator | `180.0` | Maximum longitude bound for deterministic device coordinates (`.env.example`: `97.0`). |
