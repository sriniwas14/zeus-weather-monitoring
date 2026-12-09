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

export async function fetchDeviceReadings(
  deviceId: string,
  limit = 100,
  signal?: AbortSignal,
): Promise<SensorReading[]> {
  const params = new URLSearchParams({
    device_id: deviceId,
    limit: String(limit),
  })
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

export async function fetchActiveDevices(signal?: AbortSignal): Promise<Device[]> {
  const res = await fetch(`${API_BASE}/api/devices?status=active`, { signal })
  if (!res.ok) {
    throw new Error(`Failed to fetch devices (${res.status})`)
  }
  const data = (await res.json()) as { devices?: BackendDevicePayload[] }
  return (data.devices ?? [])
    .map(normalizeDevice)
    .filter((d): d is Device => d !== null)
}

export function subscribeLiveReadings(
  onReading: (device: Device) => void,
  deviceId?: string,
): () => void {
  const url = deviceId
    ? `${API_BASE}/api/live?device_id=${encodeURIComponent(deviceId)}`
    : `${API_BASE}/api/live`
  const source = new EventSource(url)

  const handleReading = (event: MessageEvent<string>) => {
    try {
      const parsed = JSON.parse(event.data) as BackendDevicePayload
      const normalized = normalizeDevice(parsed)
      if (normalized) {
        onReading(normalized)
      }
    } catch {
      // Ignore malformed SSE frames
    }
  }

  source.addEventListener('reading', handleReading as EventListener)

  return () => {
    source.removeEventListener('reading', handleReading as EventListener)
    source.close()
  }
}
