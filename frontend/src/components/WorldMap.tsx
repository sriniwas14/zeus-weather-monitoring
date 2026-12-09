/// <reference types="vite/client" />
import { useEffect, useMemo, useRef, useState } from 'react'
import * as maplibregl from 'maplibre-gl'
import 'maplibre-gl/dist/maplibre-gl.css'
import type { Device } from '../types/device'
import { TerrainPicker, type MapTerrain } from './TerrainPicker'

export type MapProjection = 'globe' | 'mercator'

interface WorldMapProps {
  devices: Device[]
  focusedDeviceId: string | null
  selectedLocations: string[]
  pulsingDevices: Record<string, number>
  resetMapTrigger: number
  projection: MapProjection
  onSelectDevice: (deviceId: string) => void
}

const CARTO_API_KEY = (import.meta.env.VITE_CARTO_API_KEY as string | undefined)?.trim()
const CARTO_QUERY = CARTO_API_KEY ? `?key=${encodeURIComponent(CARTO_API_KEY)}` : ''

const STYLE_URLS = {
  light: `https://basemaps.cartocdn.com/gl/voyager-gl-style/style.json${CARTO_QUERY}`,
  dark: `https://basemaps.cartocdn.com/gl/dark-matter-gl-style/style.json${CARTO_QUERY}`,
}

function makeRasterStyle(
  tileUrl: string,
  attribution: string,
  overlayUrl?: string,
): maplibregl.StyleSpecification {
  const sources: maplibregl.StyleSpecification['sources'] = {
    'raster-terrain': {
      type: 'raster',
      tiles: [tileUrl],
      tileSize: 256,
      attribution,
    },
  }
  const layers: maplibregl.LayerSpecification[] = [
    {
      id: 'raster-terrain-layer',
      type: 'raster',
      source: 'raster-terrain',
      minzoom: 0,
      maxzoom: 19,
      paint: {
        'raster-fade-duration': 0,
      },
    },
  ]

  if (overlayUrl) {
    sources['raster-labels'] = {
      type: 'raster',
      tiles: [overlayUrl],
      tileSize: 256,
    }
    layers.push({
      id: 'raster-labels-layer',
      type: 'raster',
      source: 'raster-labels',
      minzoom: 0,
      maxzoom: 19,
      paint: {
        'raster-fade-duration': 0,
      },
    })
  }

  return {
    version: 8,
    glyphs: 'https://tiles.basemaps.cartocdn.com/fonts/{fontstack}/{range}.pbf',
    sources,
    layers,
  }
}

function getTerrainStyle(
  terrain: MapTerrain,
  projection: MapProjection,
): string | maplibregl.StyleSpecification {
  const effective: Exclude<MapTerrain, 'auto'> =
    terrain === 'auto'
      ? projection === 'globe'
        ? 'voyager'
        : 'dark-matter'
      : terrain

  switch (effective) {
    case 'positron':
      return `https://basemaps.cartocdn.com/gl/positron-gl-style/style.json${CARTO_QUERY}`
    case 'dark-matter':
      return STYLE_URLS.dark
    case 'satellite':
      return makeRasterStyle(
        'https://server.arcgisonline.com/ArcGIS/rest/services/World_Imagery/MapServer/tile/{z}/{y}/{x}',
        'Tiles &copy; Esri',
        'https://server.arcgisonline.com/ArcGIS/rest/services/Reference/World_Boundaries_and_Places/MapServer/tile/{z}/{y}/{x}',
      )
    case 'topographic':
      return makeRasterStyle(
        'https://server.arcgisonline.com/ArcGIS/rest/services/World_Topo_Map/MapServer/tile/{z}/{y}/{x}',
        'Tiles &copy; Esri',
      )
    case 'relief':
      return makeRasterStyle(
        'https://server.arcgisonline.com/ArcGIS/rest/services/World_Shaded_Relief/MapServer/tile/{z}/{y}/{x}',
        'Tiles &copy; Esri',
      )
    case 'voyager':
    default:
      return STYLE_URLS.light
  }
}

const SOURCE_ID = 'devices-source'
const PULSE_SOURCE_ID = 'devices-pulse-source'
const PULSE_LAYER_ID = 'devices-pulse'
const CIRCLE_LAYER_ID = 'devices-circle'
const LABEL_LAYER_ID = 'devices-label'

function getTempColor(tempC: number): string {
  if (tempC <= 5) return '#0284c7'
  if (tempC <= 20) return '#0d9488'
  if (tempC <= 27) return '#d97706'
  return '#dc2626'
}

type DeviceFeatureCollection = GeoJSON.FeatureCollection<GeoJSON.Point, {
  id: string
  label: string
  color: string
  offline: boolean
  focused: boolean
  locationLabel: string
  humidityText: string
  temperatureText: string
}>

type PulseFeatureCollection = GeoJSON.FeatureCollection<GeoJSON.Point, {
  color: string
  pulseRadius: number
  pulseOpacity: number
}>

const PULSE_DURATION_MS = 1100

function buildGeoJSON(
  devices: Device[],
  focusedDeviceId: string | null,
): DeviceFeatureCollection {
  return {
    type: 'FeatureCollection',
    features: devices.map((d) => {
      const isOffline = d.status === 'offline'
      const isFocused = d.id === focusedDeviceId
      const color = isOffline ? '#475569' : getTempColor(d.temperatureC)
      const humidityBubble =
        typeof d.humidityPct === 'number' ? ` · ${d.humidityPct.toFixed(1)}%` : ''
      const label = isOffline
        ? `☠ ${d.id}`
        : `${d.id}\n${d.temperatureC.toFixed(1)}°C${humidityBubble}`
      const locationLabel = d.country ? `${d.locationName}, ${d.country}` : d.locationName
      const humidityText =
        typeof d.humidityPct === 'number' ? ` · ${d.humidityPct.toFixed(1)}% RH` : ''

      return {
        type: 'Feature',
        geometry: {
          type: 'Point',
          coordinates: [d.lng, d.lat],
        },
        properties: {
          id: d.id,
          label,
          color,
          offline: isOffline,
          focused: isFocused,
          locationLabel,
          humidityText,
          temperatureText: `${d.temperatureC.toFixed(1)}°C`,
        },
      }
    }),
  }
}

function buildPulseGeoJSON(
  devices: Device[],
  pulseStarts: Record<string, number>,
  nowMs: number,
): PulseFeatureCollection {
  const features: PulseFeatureCollection['features'] = []
  for (const d of devices) {
    if (d.status === 'offline') continue
    const start = pulseStarts[d.id]
    if (start === undefined) continue
    const rawT = Math.min(1, Math.max(0, (nowMs - start) / PULSE_DURATION_MS))
    if (rawT >= 1) continue
    const ease = 1 - Math.pow(1 - rawT, 3)
    features.push({
      type: 'Feature',
      geometry: {
        type: 'Point',
        coordinates: [d.lng, d.lat],
      },
      properties: {
        color: getTempColor(d.temperatureC),
        pulseRadius: 7 + ease * 20,
        pulseOpacity: 0.6 * (1 - ease),
      },
    })
  }
  return {
    type: 'FeatureCollection',
    features,
  }
}

export function WorldMap({
  devices,
  focusedDeviceId,
  selectedLocations,
  pulsingDevices,
  resetMapTrigger,
  projection,
  onSelectDevice,
}: WorldMapProps) {
  const containerRef = useRef<HTMLDivElement | null>(null)
  const mapRef = useRef<maplibregl.Map | null>(null)
  const hoverPopupRef = useRef<maplibregl.Popup | null>(null)
  const prevSelectionLenRef = useRef<number>(0)

  const devicesRef = useRef<Device[]>(devices)
  devicesRef.current = devices
  const focusedRef = useRef<string | null>(focusedDeviceId)
  focusedRef.current = focusedDeviceId
  const projectionRef = useRef<MapProjection>(projection)
  projectionRef.current = projection
  const onSelectRef = useRef(onSelectDevice)
  onSelectRef.current = onSelectDevice

  const pulseStartsRef = useRef<Record<string, number>>({})
  const prevPulseTokensRef = useRef<Record<string, number>>({})
  const rafRef = useRef<number | null>(null)
  const orbitRafRef = useRef<number | null>(null)
  const [isOrbiting, setIsOrbiting] = useState(true)
  const [terrain, setTerrain] = useState<MapTerrain>('satellite')
  const lastStyleKeyRef = useRef<string>('')

  const isDarkLabels =
    terrain === 'satellite' ||
    terrain === 'dark-matter' ||
    (terrain === 'auto' && projection === 'mercator')
  const darkLabelsRef = useRef(isDarkLabels)
  darkLabelsRef.current = isDarkLabels

  const geoJSON = useMemo(
    () => buildGeoJSON(devices, focusedDeviceId),
    [devices, focusedDeviceId],
  )
  const geoJSONRef = useRef<DeviceFeatureCollection>(geoJSON)
  geoJSONRef.current = geoJSON

  // Initialize MapLibre GL map once
  useEffect(() => {
    if (!containerRef.current || mapRef.current) return

    const map = new maplibregl.Map({
      container: containerRef.current,
      style: getTerrainStyle(terrain, projection),
      center: [0, 20],
      zoom: 1.6,
      minZoom: 1.2,
      maxZoom: 12,
      maxTileCacheZoomLevels: 5,
    })
    lastStyleKeyRef.current = `${terrain}:${projection}`

    const ZOOM_STEP = 3.9 // ~15x linear scale per click (2^3.9 ≈ 14.9x)
    const customNavControl: maplibregl.IControl = {
      onAdd(m) {
        const group = document.createElement('div')
        group.className = 'maplibregl-ctrl maplibregl-ctrl-group'

        const makeBtn = (label: string, title: string, html: string, onClick: () => void) => {
          const btn = document.createElement('button')
          btn.type = 'button'
          btn.title = title
          btn.setAttribute('aria-label', label)
          btn.innerHTML = html
          btn.addEventListener('click', onClick)
          return btn
        }

        group.appendChild(
          makeBtn('Zoom in', 'Zoom in (15x)', '<span aria-hidden="true" style="font-size:18px;font-weight:600;line-height:1">+</span>', () => {
            m.easeTo({ zoom: Math.min(m.getMaxZoom(), m.getZoom() + ZOOM_STEP), duration: 400 })
          }),
        )
        group.appendChild(
          makeBtn('Zoom out', 'Zoom out (15x)', '<span aria-hidden="true" style="font-size:18px;font-weight:600;line-height:1">−</span>', () => {
            m.easeTo({ zoom: Math.max(m.getMinZoom(), m.getZoom() - ZOOM_STEP), duration: 400 })
          }),
        )
        group.appendChild(
          makeBtn('Reset bearing to north', 'Reset north', '<span aria-hidden="true" style="font-size:12px;font-weight:700;line-height:1">N</span>', () => {
            m.easeTo({ bearing: 0, pitch: 0, duration: 400 })
          }),
        )
        return group
      },
      onRemove() {},
    }

    map.addControl(customNavControl, 'bottom-left')

    const hoverPopup = new maplibregl.Popup({
      closeButton: false,
      closeOnClick: false,
      offset: 14,
      className: 'zeus-map-tooltip',
    })

    const ensureLayers = () => {
      if (!map.getSource(SOURCE_ID)) {
        map.addSource(SOURCE_ID, {
          type: 'geojson',
          data: geoJSONRef.current,
        })
      }

      if (!map.getSource(PULSE_SOURCE_ID)) {
        map.addSource(PULSE_SOURCE_ID, {
          type: 'geojson',
          data: { type: 'FeatureCollection', features: [] },
        })
      }

      if (!map.getLayer(PULSE_LAYER_ID)) {
        map.addLayer({
          id: PULSE_LAYER_ID,
          type: 'circle',
          source: PULSE_SOURCE_ID,
          paint: {
            'circle-radius': ['get', 'pulseRadius'],
            'circle-color': ['get', 'color'],
            'circle-opacity': ['get', 'pulseOpacity'],
          },
        })
      }

      if (!map.getLayer(CIRCLE_LAYER_ID)) {
        map.addLayer({
          id: CIRCLE_LAYER_ID,
          type: 'circle',
          source: SOURCE_ID,
          paint: {
            'circle-radius': ['case', ['==', ['get', 'focused'], true], 10, 7],
            'circle-color': ['get', 'color'],
            'circle-opacity': ['case', ['==', ['get', 'offline'], true], 0.6, 0.95],
            'circle-stroke-width': ['case', ['==', ['get', 'focused'], true], 3, 2],
            'circle-stroke-color': '#ffffff',
            'circle-stroke-opacity': ['case', ['==', ['get', 'offline'], true], 0.6, 0.95],
          },
        })
      }

      if (!map.getLayer(LABEL_LAYER_ID)) {
        const isDark = darkLabelsRef.current
        map.addLayer({
          id: LABEL_LAYER_ID,
          type: 'symbol',
          source: SOURCE_ID,
          layout: {
            'text-field': ['get', 'label'],
            'text-size': 11.5,
            'text-offset': [0, -1.5],
            'text-anchor': 'bottom',
            'text-allow-overlap': false,
          },
          paint: {
            'text-color': isDark ? '#f8fafc' : '#0f172a',
            'text-halo-color': isDark ? 'rgba(15, 23, 42, 0.9)' : 'rgba(255, 255, 255, 0.92)',
            'text-halo-width': 1.5,
            'text-opacity': ['case', ['==', ['get', 'offline'], true], 0.6, 1],
          },
        })
      }
    }

    map.on('style.load', () => {
      map.setProjection({ type: projectionRef.current })
      ensureLayers()
    })

    const handleEnter = (e: maplibregl.MapLayerMouseEvent) => {
      map.getCanvas().style.cursor = 'pointer'
      const feature = e.features?.[0]
      if (!feature || feature.geometry.type !== 'Point' || !feature.properties) return
      const coords = feature.geometry.coordinates as [number, number]
      const props = feature.properties as Record<string, string>

      hoverPopup
        .setLngLat(coords)
        .setHTML(
          `<div class="map-popup">
            <div class="map-popup-loc">${props.locationLabel}</div>
            <div class="map-popup-meta">ID: <strong>${props.id}</strong></div>
            <div class="map-popup-temp">${props.temperatureText}${props.humidityText}</div>
            <div class="map-popup-hint">Click to show history</div>
          </div>`,
        )
        .addTo(map)
    }

    const handleLeave = () => {
      map.getCanvas().style.cursor = ''
      hoverPopup.remove()
    }

    const handleClick = (e: maplibregl.MapLayerMouseEvent) => {
      const feature = e.features?.[0]
      const id = feature?.properties?.id as string | undefined
      if (id) {
        hoverPopup.remove()
        onSelectRef.current(id)
      }
    }

    for (const layerId of [CIRCLE_LAYER_ID, LABEL_LAYER_ID]) {
      map.on('mouseenter', layerId, handleEnter)
      map.on('mouseleave', layerId, handleLeave)
      map.on('click', layerId, handleClick)
    }

    mapRef.current = map
    hoverPopupRef.current = hoverPopup

    return () => {
      if (rafRef.current !== null) {
        cancelAnimationFrame(rafRef.current)
        rafRef.current = null
      }
      if (orbitRafRef.current !== null) {
        cancelAnimationFrame(orbitRafRef.current)
        orbitRafRef.current = null
      }
      hoverPopup.remove()
      map.remove()
      mapRef.current = null
      hoverPopupRef.current = null
    }
  }, [])

  // Push GeoJSON updates into the GPU source
  useEffect(() => {
    const map = mapRef.current
    if (!map) return
    const src = map.getSource(SOURCE_ID) as maplibregl.GeoJSONSource | undefined
    if (src) {
      src.setData(geoJSON)
    }
  }, [geoJSON])

  // Animate 60 FPS GPU sonar ring whenever pulsingDevices receives new tokens
  useEffect(() => {
    for (const id of Object.keys(prevPulseTokensRef.current)) {
      if (!(id in pulsingDevices)) {
        delete prevPulseTokensRef.current[id]
      }
    }
    const now = performance.now()
    let hasNew = false
    for (const [id, token] of Object.entries(pulsingDevices)) {
      if (prevPulseTokensRef.current[id] !== token) {
        prevPulseTokensRef.current[id] = token
        pulseStartsRef.current[id] = now
        hasNew = true
      }
    }
    if (!hasNew || rafRef.current !== null) return

    const step = (ts: number) => {
      for (const [id, start] of Object.entries(pulseStartsRef.current)) {
        if (ts - start >= PULSE_DURATION_MS) {
          delete pulseStartsRef.current[id]
        }
      }

      const map = mapRef.current
      const src = map?.getSource(PULSE_SOURCE_ID) as maplibregl.GeoJSONSource | undefined
      if (src) {
        src.setData(buildPulseGeoJSON(devicesRef.current, pulseStartsRef.current, ts))
      }

      if (Object.keys(pulseStartsRef.current).length > 0) {
        rafRef.current = requestAnimationFrame(step)
      } else {
        rafRef.current = null
      }
    }

    rafRef.current = requestAnimationFrame(step)
  }, [pulsingDevices])

  // Swap basemap style when projection or terrain changes
  useEffect(() => {
    const map = mapRef.current
    if (!map) return
    const styleKey = `${terrain}:${projection}`
    if (lastStyleKeyRef.current === styleKey) return
    lastStyleKeyRef.current = styleKey
    map.setStyle(getTerrainStyle(terrain, projection))
  }, [projection, terrain])

  // Switch projection between 3D globe and flat mercator
  useEffect(() => {
    if (projection !== 'globe') {
      setIsOrbiting(false)
    }
    const map = mapRef.current
    if (!map || !map.isStyleLoaded()) return
    map.setProjection({ type: projection })
  }, [projection])

  // Gentle 3D globe orbit when enabled
  useEffect(() => {
    if (!isOrbiting || projection !== 'globe') {
      if (orbitRafRef.current !== null) {
        cancelAnimationFrame(orbitRafRef.current)
        orbitRafRef.current = null
      }
      return
    }

    const map = mapRef.current
    if (!map) return

    let lastTs = performance.now()
    const degreesPerSec = 8

    const stopOnInteract = () => setIsOrbiting(false)
    map.on('dragstart', stopOnInteract)
    map.on('wheel', stopOnInteract)
    map.on('touchstart', stopOnInteract)
    map.on('zoomstart', stopOnInteract)

    const spin = (ts: number) => {
      const dt = (ts - lastTs) / 1000
      lastTs = ts
      if (!map.isZooming()) {
        const c = map.getCenter()
        const nextLng = ((c.lng + degreesPerSec * dt + 180) % 360) - 180
        map.jumpTo({ center: [nextLng, c.lat] })
      }
      orbitRafRef.current = requestAnimationFrame(spin)
    }

    orbitRafRef.current = requestAnimationFrame(spin)

    return () => {
      map.off('dragstart', stopOnInteract)
      map.off('wheel', stopOnInteract)
      map.off('touchstart', stopOnInteract)
      map.off('zoomstart', stopOnInteract)
      if (orbitRafRef.current !== null) {
        cancelAnimationFrame(orbitRafRef.current)
        orbitRafRef.current = null
      }
    }
  }, [isOrbiting, projection])

  // Fit bounds when selectedLocations changes
  useEffect(() => {
    const map = mapRef.current
    if (!map) return

    const currentDevices = devicesRef.current
    if (selectedLocations.length > 0 && currentDevices.length > 0) {
      if (currentDevices.length === 1) {
        map.flyTo({ center: [currentDevices[0].lng, currentDevices[0].lat], zoom: 5, duration: 700 })
      } else {
        const bounds = new maplibregl.LngLatBounds()
        currentDevices.forEach((d) => bounds.extend([d.lng, d.lat]))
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
  }, [selectedLocations])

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

  return (
    <div className={`world-map-wrap ${projection === 'globe' ? 'is-globe' : ''}`}>
      <div ref={containerRef} className="world-map" aria-label="Global temperature map" />
      <div className="map-controls">
        <TerrainPicker value={terrain} onChange={setTerrain} />

        {projection === 'globe' && (
          <button
            type="button"
            className={`orbit-toggle-btn ${isOrbiting ? 'is-active' : ''}`}
            onClick={() => setIsOrbiting((prev) => !prev)}
            aria-label={isOrbiting ? 'Pause globe orbit' : 'Start globe orbit'}
            title={isOrbiting ? 'Pause Orbit' : 'Orbit Globe'}
          >
            <svg viewBox="0 0 24 24" fill="none" aria-hidden="true">
              <path
                d="M20 12a8 8 0 1 1-2.34-5.66"
                stroke="currentColor"
                strokeWidth="1.9"
                strokeLinecap="round"
              />
              <path
                d="M20 4.5v4h-4"
                stroke="currentColor"
                strokeWidth="1.9"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
              {isOrbiting ? (
                <path
                  d="M10.25 9.75v4.5M13.75 9.75v4.5"
                  stroke="currentColor"
                  strokeWidth="1.9"
                  strokeLinecap="round"
                />
              ) : (
                <path
                  d="M10.5 9.25v5.5l4.25-2.75-4.25-2.75Z"
                  fill="currentColor"
                />
              )}
            </svg>
          </button>
        )}
      </div>
    </div>
  )
}
