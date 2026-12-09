export type DeviceStatus = 'active' | 'offline'

export interface Device {
  id: string
  locationName: string
  country: string
  lat: number
  lng: number
  temperatureC: number
  humidityPct?: number
  sequenceNo?: number
  status: DeviceStatus
  updatedAt: string
}

export interface SensorReading {
  id: string
  updatedAt: string
  sequenceNo: number
  temperatureC: number
  humidityPct: number
  lat?: number
  lng?: number
  receivedAt?: string
}
