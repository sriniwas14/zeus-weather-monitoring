import { useEffect, useRef } from 'react'
import L from 'leaflet'
import type { Device } from '../types/device'

export type Theme = 'light' | 'dark'

interface WorldMapProps {
  devices: Device[]
  focusedDeviceId: string | null
  selectedLocations: string[]
  theme: Theme
  onSelectDevice: (deviceId: string) => void
}

const TILE_URLS: Record<Theme, string> = {
  light: 'https://{s}.basemaps.cartocdn.com/light_all/{z}/{x}/{y}{r}.png',
  dark: 'https://{s}.basemaps.cartocdn.com/dark_all/{z}/{x}/{y}{r}.png',
}

function getTempBand(tempC: number): string {
  if (tempC <= 5) return 'temp-cold'
  if (tempC <= 20) return 'temp-mild'
  if (tempC <= 27) return 'temp-warm'
  return 'temp-hot'
}

export function WorldMap({
  devices,
  focusedDeviceId,
  selectedLocations,
  theme,
  onSelectDevice,
}: WorldMapProps) {
  const containerRef = useRef<HTMLDivElement | null>(null)
  const mapRef = useRef<L.Map | null>(null)
  const tileLayerRef = useRef<L.TileLayer | null>(null)
  const markersLayerRef = useRef<L.LayerGroup | null>(null)
  const prevSelectionLenRef = useRef<number>(0)
  const devicesRef = useRef<Device[]>(devices)
  devicesRef.current = devices

  // Initialize Leaflet map once
  useEffect(() => {
    if (!containerRef.current || mapRef.current) return

    const map = L.map(containerRef.current, {
      center: [20, 0],
      zoom: 2,
      minZoom: 2,
      maxZoom: 12,
      zoomControl: false,
      worldCopyJump: true,
    })

    L.control.zoom({ position: 'bottomleft' }).addTo(map)

    const tileLayer = L.tileLayer(TILE_URLS[theme], {
      attribution: '&copy; OpenStreetMap &copy; CARTO',
      subdomains: 'abcd',
      maxZoom: 19,
    }).addTo(map)

    const markersLayer = L.layerGroup().addTo(map)

    mapRef.current = map
    tileLayerRef.current = tileLayer
    markersLayerRef.current = markersLayer

    return () => {
      map.remove()
      mapRef.current = null
      tileLayerRef.current = null
      markersLayerRef.current = null
    }
  }, [])

  // Swap basemap tiles when theme changes
  useEffect(() => {
    if (!tileLayerRef.current) return
    tileLayerRef.current.setUrl(TILE_URLS[theme])
  }, [theme])

  // Render temperature markers
  useEffect(() => {
    const layer = markersLayerRef.current
    if (!layer) return

    layer.clearLayers()

    devices.forEach((device) => {
      const isFocused = device.id === focusedDeviceId
      const band = getTempBand(device.temperatureC)
      const icon = L.divIcon({
        className: 'temp-marker-wrapper',
        html: `
          <div class="temp-marker ${band} ${isFocused ? 'is-focused' : ''}">
            <span class="temp-marker-dot"></span>
            <span class="temp-marker-val">${device.temperatureC.toFixed(1)}°C</span>
          </div>
        `,
        iconSize: [74, 28],
        iconAnchor: [37, 14],
      })

      const marker = L.marker([device.lat, device.lng], { icon })
      const locationLabel = device.country
        ? `${device.locationName}, ${device.country}`
        : device.locationName
      const humidityLine =
        typeof device.humidityPct === 'number'
          ? ` · ${device.humidityPct.toFixed(1)}% RH`
          : ''
      marker.bindPopup(
        `<div class="map-popup">
          <div class="map-popup-loc">${locationLabel}</div>
          <div class="map-popup-meta">ID: <strong>${device.id}</strong></div>
          <div class="map-popup-temp">${device.temperatureC.toFixed(1)}°C${humidityLine}</div>
        </div>`,
        { closeButton: false, offset: [0, -8] },
      )
      marker.on('click', () => onSelectDevice(device.id))
      marker.addTo(layer)
    })
  }, [devices, focusedDeviceId, onSelectDevice])

  // Fit bounds when selectedLocations changes
  useEffect(() => {
    const map = mapRef.current
    if (!map) return

    if (selectedLocations.length > 0 && devices.length > 0) {
      if (devices.length === 1) {
        map.flyTo([devices[0].lat, devices[0].lng], 5, { duration: 0.7 })
      } else {
        const bounds = L.latLngBounds(devices.map((d) => [d.lat, d.lng] as [number, number]))
        map.flyToBounds(bounds, {
          paddingTopLeft: [32, 88],
          paddingBottomRight: [370, 32],
          maxZoom: 6,
          duration: 0.7,
        })
      }
    } else if (prevSelectionLenRef.current > 0 && selectedLocations.length === 0) {
      map.flyTo([20, 0], 2, { duration: 0.7 })
    }

    prevSelectionLenRef.current = selectedLocations.length
  }, [selectedLocations, devices])

  // Pan to focused device when clicked from sidebar
  useEffect(() => {
    const map = mapRef.current
    if (!map || !focusedDeviceId) return

    const target = devicesRef.current.find((d) => d.id === focusedDeviceId)
    if (target) {
      map.flyTo([target.lat, target.lng], Math.max(map.getZoom(), 5), {
        duration: 0.65,
      })
    }
  }, [focusedDeviceId])

  return <div ref={containerRef} className="world-map" aria-label="Global temperature map" />
}
