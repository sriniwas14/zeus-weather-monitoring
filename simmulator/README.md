# Zeus Sensor Simmulator

A lightweight Go MQTT sensor simulator for Zeus Monitoring. Each simulator instance emulates an independent weather/environmental sensor with a fixed random geographic location and continuously evolving temperature and humidity readings.

## Startup Behavior

On startup, the simulator pool:
1. Loads configuration from the environment (and `.env` / `../.env` when run locally).
2. Spawns `CONCURRENT_SIMMULATORS` concurrent devices with persistent, deterministic IDs (`sim-1`, `sim-2`, ..., `sim-N`), or uses `SIMMIULATOR_DEVICE_ID` when `CONCURRENT_SIMMULATORS=1`.
3. Assigns each `sim-i` deterministic coordinates (`latitude` in `[-60, 70]`, `longitude` in `[-180, 180]`) and baseline temperature/humidity seeded from its device ID, so restarts reuse the same device and location without creating duplicate devices in TimescaleDB.
4. Connects each device to the MQTT broker and publishes a device registration event to `MQTT_NAMESPACE/MQTT_CONNECTION_TOPIC` (default `zeus/connection`):
   ```json
   {
     "device_id": "sim-a1b2c3d4",
     "device_type": "temperature-humidity-simulator",
     "event": "register",
     "timestamp": "2026-12-09T12:20:00Z",
     "location": {
       "latitude": 12.9716,
       "longitude": 77.5946
     }
   }
   ```

## Ornstein-Uhlenbeck Progression & `SIMMIULATOR_PING_DURATION`

The simulator separates **physical state evolution** from **MQTT publish cadence**:

- **1-second progression**: Every `1s`, both `temperature_c` and `humidity_pct` advance by $\Delta t = 1\,\text{s}$ using the exact discrete-time **Ornstein-Uhlenbeck** mean-reverting stochastic process:
  $$X_{t+\Delta t} = X_t e^{-\theta \Delta t} + \mu (1 - e^{-\theta \Delta t}) + \sigma \sqrt{\frac{1 - e^{-2\theta \Delta t}}{2\theta}}\,Z, \quad Z \sim \mathcal{N}(0, 1)$$
  - **Temperature**: $\theta = 0.05\,\text{s}^{-1}$, $\sigma = 0.15\,^\circ\text{C}/\sqrt{\text{s}}$, clamped to `[-40, 85]` °C.
  - **Humidity**: $\theta = 0.05\,\text{s}^{-1}$, $\sigma = 0.30\,\%/\sqrt{\text{s}}$, clamped to `[0, 100]` %.
- **Ping cadence (`SIMMIULATOR_PING_DURATION`)**: Every `SIMMIULATOR_PING_DURATION` seconds (default `5`), the simulator publishes the latest state to `MQTT_NAMESPACE/MQTT_TEMPERATURE_TOPIC` (default `zeus/temperature`):
  ```json
  {
    "device_id": "sim-a1b2c3d4",
    "timestamp": "2026-12-09T12:20:05Z",
    "sequence_no": 1,
    "temperature_c": 24.6,
    "humidity_pct": 58.2,
    "location": {
      "latitude": 12.9716,
      "longitude": 77.5946
    }
  }
  ```

## Environment Variables

| Variable | Default | Description |
| --- | --- | --- |
| `SIMMIULATOR_PING_DURATION` | `5` | Publish interval in seconds (must be `>= 1`). |
| `CONCURRENT_SIMMULATORS` | `1` | Number of concurrent persistent devices (`sim-1` .. `sim-N`) to run. |
| `SIMMIULATOR_DEVICE_ID` | `sim-1` .. `sim-N` | Optional fixed device ID (only used when `CONCURRENT_SIMMULATORS=1`). |
| `SIMMIULATOR_DEVICE_TYPE` | `temperature-humidity-simulator` | Device type sent in the startup registration payload. |
| `MQTT_BROKER` | `tcp://127.0.0.1:1883` | MQTT broker URL (`tcp://mosquitto:1883` in Compose). |
| `MQTT_NAMESPACE` | `zeus` | Topic namespace prefix. |
| `MQTT_CONNECTION_TOPIC` | `connection` | Subtopic for startup registration. |
| `MQTT_TEMPERATURE_TOPIC` | `temperature` | Subtopic for telemetry readings. |

## Running

### With Docker Compose
Set `CONCURRENT_SIMMULATORS` and `SIMMIULATOR_PING_DURATION` in the root `.env`, then run:
```bash
docker compose up --build
```

### Locally (Host)
```bash
cd simmulator
MQTT_BROKER=tcp://127.0.0.1:1883 go run ./cmd
```

### Tests
```bash
cd simmulator
go vet ./... && go test -v -race ./...
```
