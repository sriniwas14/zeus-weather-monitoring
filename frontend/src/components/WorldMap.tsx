/// <reference types="vite/client" />
import { useEffect, useRef } from 'react'
import L from 'leaflet'
import 'maplibre-gl/dist/maplibre-gl.css'
import '@maplibre/maplibre-gl-leaflet'
import type { Device } from '../types/device'

export type Theme = 'light' | 'dark'

interface WorldMapProps {
  devices: Device[]
  focusedDeviceId: string | null
  selectedLocations: string[]
  resetMapTrigger: number
  theme: Theme
  onSelectDevice: (deviceId: string) => void
}

const CARTO_API_KEY = (import.meta.env.VITE_CARTO_API_KEY as string | undefined)?.trim()
const CARTO_QUERY = CARTO_API_KEY ? `?key=${encodeURIComponent(CARTO_API_KEY)}` : ''

const STYLE_URLS: Record<Theme, string> = {
  light: `https://basemaps.cartocdn.com/gl/voyager-gl-style/style.json${CARTO_QUERY}`,
  dark: `https://basemaps.cartocdn.com/gl/dark-matter-gl-style/style.json${CARTO_QUERY}`,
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
  resetMapTrigger,
  theme,
  onSelectDevice,
}: WorldMapProps) {
  const containerRef = useRef<HTMLDivElement | null>(null)
  const mapRef = useRef<L.Map | null>(null)
  const glLayerRef = useRef<L.MaplibreGL | null>(null)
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

    const glLayer = L.maplibreGL({
      style: STYLE_URLS[theme],
    }).addTo(map)

    const markersLayer = L.layerGroup().addTo(map)

    mapRef.current = map
    glLayerRef.current = glLayer
    markersLayerRef.current = markersLayer

    return () => {
      map.remove()
      mapRef.current = null
      glLayerRef.current = null
      markersLayerRef.current = null
    }
  }, [])

  // Swap vector basemap style when theme changes
  useEffect(() => {
    if (!glLayerRef.current) return
    glLayerRef.current.getMaplibreMap().setStyle(STYLE_URLS[theme])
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
      marker.bindTooltip(
        `<div class="map-popup">
          <div class="map-popup-loc">${locationLabel}</div>
          <div class="map-popup-meta">ID: <strong>${device.id}</strong></div>
          <div class="map-popup-temp">${device.temperatureC.toFixed(1)}°C${humidityLine}</div>
          <div class="map-popup-hint">Click to show history</div>
        </div>`,
        { direction: 'top', offset: [0, -14], opacity: 0.96 },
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

  // Refocus map to show the whole world when requested
  useEffect(() => {
    const map = mapRef.current
    if (!map || resetMapTrigger === 0) return
    map.flyTo([20, 0], 2, { duration: 0.7 })
  }, [resetMapTrigger])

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
