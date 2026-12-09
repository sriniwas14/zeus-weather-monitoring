/// <reference types="vite/client" />
import type { Device, DeviceStatus, SensorReading } from '../types/device'

const API_BASE = (import.meta.env.VITE_API_URL as string | undefined)?.replace(/\/+$/, '') || 'http://localhost:8080'

interface BackendDevicePayload {
  id?: string
  locationName?: string
  country?: string
  lat?: number
  lng?: number
  temperatureC?: number
  humidityPct?: number
  sequence_no?: number
  status?: DeviceStatus
  updatedAt?: string
  receivedAt?: string
}

function formatCoords(lat: number, lng: number): string {
  return `${lat.toFixed(2)}°, ${lng.toFixed(2)}°`
}

function normalizeDevice(raw: BackendDevicePayload): Device | null {
  if (
    !raw.id ||
    typeof raw.lat !== 'number' ||
    typeof raw.lng !== 'number' ||
    typeof raw.temperatureC !== 'number'
  ) {
    return null
  }

  return {
    id: raw.id,
    locationName: raw.locationName?.trim() || formatCoords(raw.lat, raw.lng),
    country: raw.country?.trim() || '',
    lat: raw.lat,
    lng: raw.lng,
    temperatureC: raw.temperatureC,
    humidityPct: typeof raw.humidityPct === 'number' ? raw.humidityPct : undefined,
    sequenceNo: typeof raw.sequence_no === 'number' ? raw.sequence_no : undefined,
    status: raw.status === 'offline' ? 'offline' : 'active',
    updatedAt: raw.updatedAt || new Date().toISOString(),
  }
}

export interface TimeRangeFilter {
  from?: string
  to?: string
}

export async function fetchDeviceReadings(
  deviceId: string,
  limit = 100,
  range?: TimeRangeFilter,
  signal?: AbortSignal,
): Promise<SensorReading[]> {
  const params = new URLSearchParams({
    device_id: deviceId,
    limit: String(limit),
  })
  if (range?.from) {
    params.set('from', range.from)
  }
  if (range?.to) {
    params.set('to', range.to)
  }
  const res = await fetch(`${API_BASE}/api/readings?${params.toString()}`, { signal })
  if (!res.ok) {
    throw new Error(`Failed to fetch readings (${res.status})`)
  }
  const data = (await res.json()) as { readings?: BackendDevicePayload[] }
  return (data.readings ?? [])
    .filter(
      (r): r is BackendDevicePayload & { id: string; temperatureC: number; humidityPct: number } =>
        Boolean(r.id) && typeof r.temperatureC === 'number' && typeof r.humidityPct === 'number',
    )
    .map((r) => ({
      id: r.id,
      updatedAt: r.updatedAt || new Date().toISOString(),
      sequenceNo: typeof r.sequence_no === 'number' ? r.sequence_no : 0,
      temperatureC: r.temperatureC,
      humidityPct: r.humidityPct,
      lat: typeof r.lat === 'number' ? r.lat : undefined,
      lng: typeof r.lng === 'number' ? r.lng : undefined,
      receivedAt: r.receivedAt,
    }))
}

export async function fetchActiveDevices(
  range?: TimeRangeFilter,
  signal?: AbortSignal,
): Promise<Device[]> {
  const params = new URLSearchParams()
  if (range?.from) {
    params.set('from', range.from)
  }
  if (range?.to) {
    params.set('to', range.to)
  }

  const query = params.toString()
  const res = await fetch(`${API_BASE}/api/devices${query ? `?${query}` : ''}`, { signal })
  if (!res.ok) {
    throw new Error(`Failed to fetch devices (${res.status})`)
  }
  const data = (await res.json()) as { devices?: BackendDevicePayload[] }
  return (data.devices ?? [])
    .map(normalizeDevice)
    .filter((d): d is Device => d !== null)
}

export function subscribeLiveReadings(
  onReadings: (devices: Device[]) => void,
  deviceId?: string,
): () => void {
  const url = deviceId
    ? `${API_BASE}/api/live?device_id=${encodeURIComponent(deviceId)}`
    : `${API_BASE}/api/live`
  const source = new EventSource(url)

  const handleBatch = (event: MessageEvent<string>) => {
    try {
      const parsed = JSON.parse(event.data) as BackendDevicePayload[]
      if (!Array.isArray(parsed)) return
      const normalized = parsed
        .map(normalizeDevice)
        .filter((d): d is Device => d !== null)
      if (normalized.length > 0) {
        onReadings(normalized)
      }
    } catch {
      // Ignore malformed SSE frames
    }
  }

  const handleSingle = (event: MessageEvent<string>) => {
    try {
      const parsed = JSON.parse(event.data) as BackendDevicePayload
      const normalized = normalizeDevice(parsed)
      if (normalized) {
        onReadings([normalized])
      }
    } catch {
      // Ignore malformed SSE frames
    }
  }

  source.addEventListener('readings', handleBatch as EventListener)
  source.addEventListener('reading', handleSingle as EventListener)

  return () => {
    source.removeEventListener('readings', handleBatch as EventListener)
    source.removeEventListener('reading', handleSingle as EventListener)
    source.close()
  }
}

export async function setDevicePower(deviceId: string, enabled: boolean): Promise<void> {
  const res = await fetch(`${API_BASE}/api/devices/${encodeURIComponent(deviceId)}/power`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ enabled }),
  })
  if (!res.ok) {
    throw new Error(`Failed to toggle device power (${res.status})`)
  }
}
