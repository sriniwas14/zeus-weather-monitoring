/// <reference types="vite/client" />
import { useEffect, useRef } from 'react'
import * as maplibregl from 'maplibre-gl'
import 'maplibre-gl/dist/maplibre-gl.css'
import type { Device } from '../types/device'

export type Theme = 'light' | 'dark'
export type MapProjection = 'globe' | 'mercator'

interface WorldMapProps {
  devices: Device[]
  focusedDeviceId: string | null
  selectedLocations: string[]
  pulsingDevices: Record<string, number>
  resetMapTrigger: number
  theme: Theme
  projection: MapProjection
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

const SKULL_SVG = `<svg class="skull-icon" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M12 2C7.03 2 3 5.8 3 10.5c0 2.9 1.54 5.45 3.9 6.98V20a1 1 0 0 0 1 1h1.5v-2h1.5v2h2.2v-2h1.5v2H16a1 1 0 0 0 1-1v-2.52C19.46 15.95 21 13.4 21 10.5 21 5.8 16.97 2 12 2Zm-3.25 10.5a1.75 1.75 0 1 1 0-3.5 1.75 1.75 0 0 1 0 3.5Zm6.5 0a1.75 1.75 0 1 1 0-3.5 1.75 1.75 0 0 1 0 3.5Z"/></svg>`

export function WorldMap({
  devices,
  focusedDeviceId,
  selectedLocations,
  pulsingDevices,
  resetMapTrigger,
  theme,
  projection,
  onSelectDevice,
}: WorldMapProps) {
  const containerRef = useRef<HTMLDivElement | null>(null)
  const mapRef = useRef<maplibregl.Map | null>(null)
  const markersRef = useRef<maplibregl.Marker[]>([])
  const hoverPopupRef = useRef<maplibregl.Popup | null>(null)
  const prevSelectionLenRef = useRef<number>(0)
  const devicesRef = useRef<Device[]>(devices)
  devicesRef.current = devices
  const projectionRef = useRef<MapProjection>(projection)
  projectionRef.current = projection

  // Initialize MapLibre GL map once
  useEffect(() => {
    if (!containerRef.current || mapRef.current) return

    const map = new maplibregl.Map({
      container: containerRef.current,
      style: STYLE_URLS[theme],
      center: [0, 20],
      zoom: 1.6,
      minZoom: 1.2,
      maxZoom: 12,
    })

    map.addControl(new maplibregl.NavigationControl({ showCompass: true }), 'bottom-left')

    map.on('style.load', () => {
      map.setProjection({ type: projectionRef.current })
    })

    const hoverPopup = new maplibregl.Popup({
      closeButton: false,
      closeOnClick: false,
      offset: 18,
      className: 'zeus-map-tooltip',
    })

    mapRef.current = map
    hoverPopupRef.current = hoverPopup

    return () => {
      hoverPopup.remove()
      markersRef.current.forEach((m) => m.remove())
      markersRef.current = []
      map.remove()
      mapRef.current = null
      hoverPopupRef.current = null
    }
  }, [])

  // Swap vector basemap style when theme changes
  useEffect(() => {
    const map = mapRef.current
    if (!map) return
    map.setStyle(STYLE_URLS[theme])
  }, [theme])

  // Switch projection between 3D globe and flat mercator
  useEffect(() => {
    const map = mapRef.current
    if (!map || !map.isStyleLoaded()) return
    map.setProjection({ type: projection })
  }, [projection])

  // Render temperature pills
  useEffect(() => {
    const map = mapRef.current
    const hoverPopup = hoverPopupRef.current
    if (!map) return

    markersRef.current.forEach((m) => m.remove())
    markersRef.current = []
    hoverPopup?.remove()

    devices.forEach((device) => {
      const isFocused = device.id === focusedDeviceId
      const isOffline = device.status === 'offline'
      const isPulsing = !isOffline && Boolean(pulsingDevices[device.id])
      const band = isOffline ? 'is-offline' : getTempBand(device.temperatureC)

      const wrapper = document.createElement('div')
      wrapper.className = 'temp-marker-wrapper'
      wrapper.innerHTML = isOffline
        ? `
          <div class="temp-marker is-offline ${isFocused ? 'is-focused' : ''}">
            ${SKULL_SVG}
            <span class="temp-marker-val">${device.id}</span>
          </div>
        `
        : `
          <div class="temp-marker ${band} ${isFocused ? 'is-focused' : ''} ${isPulsing ? 'is-pulsing' : ''}">
            <span class="temp-marker-dot"></span>
            <span class="temp-marker-name">${device.id}</span>
            <span class="temp-marker-val">${device.temperatureC.toFixed(1)}°C</span>
          </div>
        `

      const locationLabel = device.country
        ? `${device.locationName}, ${device.country}`
        : device.locationName
      const humidityLine =
        typeof device.humidityPct === 'number'
          ? ` · ${device.humidityPct.toFixed(1)}% RH`
          : ''

      wrapper.addEventListener('mouseenter', () => {
        if (!hoverPopup) return
        hoverPopup
          .setLngLat([device.lng, device.lat])
          .setHTML(
            `<div class="map-popup">
              <div class="map-popup-loc">${locationLabel}</div>
              <div class="map-popup-meta">ID: <strong>${device.id}</strong></div>
              <div class="map-popup-temp">${device.temperatureC.toFixed(1)}°C${humidityLine}</div>
              <div class="map-popup-hint">Click to show history</div>
            </div>`,
          )
          .addTo(map)
      })

      wrapper.addEventListener('mouseleave', () => {
        hoverPopup?.remove()
      })

      wrapper.addEventListener('click', (e) => {
        e.stopPropagation()
        hoverPopup?.remove()
        onSelectDevice(device.id)
      })

      const marker = new maplibregl.Marker({ element: wrapper, anchor: 'center' })
        .setLngLat([device.lng, device.lat])
        .addTo(map)

      markersRef.current.push(marker)
    })
  }, [devices, focusedDeviceId, pulsingDevices, onSelectDevice])

  // Fit bounds when selectedLocations changes
  useEffect(() => {
    const map = mapRef.current
    if (!map) return

    if (selectedLocations.length > 0 && devices.length > 0) {
      if (devices.length === 1) {
        map.flyTo({ center: [devices[0].lng, devices[0].lat], zoom: 5, duration: 700 })
      } else {
        const bounds = new maplibregl.LngLatBounds()
        devices.forEach((d) => bounds.extend([d.lng, d.lat]))
        map.fitBounds(bounds, {
          padding: { top: 88, right: 370, bottom: 32, left: 32 },
          maxZoom: 6,
          duration: 700,
        })
      }
    } else if (prevSelectionLenRef.current > 0 && selectedLocations.length === 0) {
      map.flyTo({ center: [0, 20], zoom: 1.6, duration: 700 })
    }

    prevSelectionLenRef.current = selectedLocations.length
  }, [selectedLocations, devices])

  // Refocus map to show the whole world when requested
  useEffect(() => {
    const map = mapRef.current
    if (!map || resetMapTrigger === 0) return
    map.flyTo({ center: [0, 20], zoom: 1.6, duration: 700 })
  }, [resetMapTrigger])

  // Pan to focused device when clicked from sidebar
  useEffect(() => {
    const map = mapRef.current
    if (!map || !focusedDeviceId) return

    const target = devicesRef.current.find((d) => d.id === focusedDeviceId)
    if (target) {
      map.flyTo({
        center: [target.lng, target.lat],
        zoom: Math.max(map.getZoom(), 4.5),
        duration: 650,
      })
    }
  }, [focusedDeviceId])

  return <div ref={containerRef} className="world-map" aria-label="Global temperature map" />
}
