import { lazy, Suspense, useEffect, useMemo, useRef, useState } from 'react'
import { fetchActiveDevices, setDevicePower, subscribeLiveReadings, type TimeRangeFilter } from './api/devices'
import { DeviceSidebar } from './components/DeviceSidebar'
import { LocationToolbar } from './components/LocationToolbar'
import { WorldMap, type MapProjection, type Theme } from './components/WorldMap'
import type { Device } from './types/device'

const DeviceDetailDialog = lazy(() =>
  import('./components/DeviceDetailDialog').then((m) => ({ default: m.DeviceDetailDialog })),
)

export function App() {
  const [theme, setTheme] = useState<Theme>('light')
  const [projection, setProjection] = useState<MapProjection>('mercator')
  const [devicesById, setDevicesById] = useState<Record<string, Device>>({})
  const [selectedLocations, setSelectedLocations] = useState<string[]>([])
  const [focusedDeviceId, setFocusedDeviceId] = useState<string | null>(null)
  const [dialogDeviceId, setDialogDeviceId] = useState<string | null>(null)
  const [resetMapTrigger, setResetMapTrigger] = useState(0)
  const [fromTime, setFromTime] = useState('')
  const [toTime, setToTime] = useState('')
  const [activePreset, setActivePreset] = useState<string | null>(null)
  const [pulsingDevices, setPulsingDevices] = useState<Record<string, number>>({})
  const [pendingPowerIds, setPendingPowerIds] = useState<Record<string, boolean>>({})
  const pulseTimersRef = useRef<Record<string, number>>({})
  const pulseSeqRef = useRef(0)

  const timeRange = useMemo<TimeRangeFilter>(() => {
    const range: TimeRangeFilter = {}
    if (fromTime) {
      const d = new Date(fromTime)
      if (!Number.isNaN(d.getTime())) range.from = d.toISOString()
    }
    if (toTime) {
      const d = new Date(toTime)
      if (!Number.isNaN(d.getTime())) range.to = d.toISOString()
    }
    return range
  }, [fromTime, toTime])

  useEffect(() => {
    const controller = new AbortController()

    fetchActiveDevices(timeRange, controller.signal)
      .then((initial) => {
        const next: Record<string, Device> = {}
        for (const d of initial) {
          next[d.id] = d
        }
        setDevicesById(next)
      })
      .catch((err) => {
        if ((err as Error).name !== 'AbortError') {
          console.error('Failed to load devices:', err)
        }
      })

    return () => {
      controller.abort()
    }
  }, [timeRange])

  useEffect(() => {
    if (timeRange.to) return

    const unsubscribe = subscribeLiveReadings((incomingList) => {
      setDevicesById((prev) => {
        const next = { ...prev }
        for (const incoming of incomingList) {
          next[incoming.id] = incoming
        }
        return next
      })

      setPulsingDevices((prev) => {
        const next = { ...prev }
        for (const incoming of incomingList) {
          pulseSeqRef.current += 1
          next[incoming.id] = pulseSeqRef.current
        }
        return next
      })

      for (const incoming of incomingList) {
        const existingTimer = pulseTimersRef.current[incoming.id]
        if (existingTimer) {
          window.clearTimeout(existingTimer)
        }
        pulseTimersRef.current[incoming.id] = window.setTimeout(() => {
          setPulsingDevices((prev) => {
            if (!(incoming.id in prev)) return prev
            const next = { ...prev }
            delete next[incoming.id]
            return next
          })
          delete pulseTimersRef.current[incoming.id]
        }, 1150)
      }
    })

    return () => {
      unsubscribe()
      Object.values(pulseTimersRef.current).forEach((id) => window.clearTimeout(id))
      pulseTimersRef.current = {}
    }
  }, [timeRange.to])

  useEffect(() => {
    if (timeRange.to) return

    const interval = window.setInterval(() => {
      const cutoff = Date.now() - 60_000
      setDevicesById((prev) => {
        let changed = false
        const next: Record<string, Device> = { ...prev }
        for (const [id, d] of Object.entries(prev)) {
          const ts = new Date(d.updatedAt).getTime()
          if (d.status === 'active' && !Number.isNaN(ts) && ts < cutoff) {
            changed = true
            next[id] = { ...d, status: 'offline' }
          }
        }
        return changed ? next : prev
      })
    }, 15_000)

    return () => window.clearInterval(interval)
  }, [timeRange.to])

  const devices = useMemo(() => Object.values(devicesById), [devicesById])
  const activeDevices = devices

  const locationOptions = useMemo(() => {
    const seen = new Set<string>()
    return activeDevices
      .filter((d) => {
        if (seen.has(d.locationName)) return false
        seen.add(d.locationName)
        return true
      })
      .map((d) => ({
        locationName: d.locationName,
        country: d.country,
      }))
  }, [activeDevices])

  const visibleDevices = useMemo(() => {
    if (selectedLocations.length === 0) return activeDevices
    return activeDevices.filter((d) =>
      selectedLocations.includes(d.locationName),
    )
  }, [activeDevices, selectedLocations])

  function handleToggleLocation(locationName: string) {
    setSelectedLocations((prev) =>
      prev.includes(locationName)
        ? prev.filter((item) => item !== locationName)
        : [...prev, locationName],
    )
    setFocusedDeviceId(null)
  }

  function handleClearLocations() {
    setSelectedLocations([])
    setFocusedDeviceId(null)
  }

  async function handleTogglePower(deviceId: string, nextEnabled: boolean) {
    setPendingPowerIds((prev) => ({ ...prev, [deviceId]: true }))
    try {
      await setDevicePower(deviceId, nextEnabled)
      setDevicesById((prev) => {
        const cur = prev[deviceId]
        if (!cur) return prev
        return {
          ...prev,
          [deviceId]: { ...cur, status: nextEnabled ? 'active' : 'offline' },
        }
      })
    } catch (err) {
      console.error('Failed to toggle device power:', err)
    } finally {
      setPendingPowerIds((prev) => {
        const next = { ...prev }
        delete next[deviceId]
        return next
      })
    }
  }

  const dialogDevice = dialogDeviceId ? (devicesById[dialogDeviceId] ?? null) : null

  return (
    <div className="dashboard-shell" data-theme={theme}>
      <LocationToolbar
        locations={locationOptions}
        selectedLocations={selectedLocations}
        fromTime={fromTime}
        toTime={toTime}
        activePreset={activePreset}
        theme={theme}
        projection={projection}
        onToggleLocation={handleToggleLocation}
        onClearLocations={handleClearLocations}
        onFromChange={(val) => {
          setActivePreset(null)
          setFromTime(val)
        }}
        onToChange={(val) => {
          setActivePreset(null)
          setToTime(val)
        }}
        onSelectPreset={(presetKey, fromLocal) => {
          setActivePreset(presetKey)
          setFromTime(fromLocal)
          setToTime('')
        }}
        onClearTime={() => {
          setActivePreset(null)
          setFromTime('')
          setToTime('')
        }}
        onResetMap={() => {
          setFocusedDeviceId(null)
          setResetMapTrigger((n) => n + 1)
        }}
        onToggleProjection={() =>
          setProjection((prev) => (prev === 'globe' ? 'mercator' : 'globe'))
        }
        onToggleTheme={() =>
          setTheme((prev) => (prev === 'light' ? 'dark' : 'light'))
        }
      />

      <WorldMap
        devices={visibleDevices}
        focusedDeviceId={focusedDeviceId}
        selectedLocations={selectedLocations}
        pulsingDevices={pulsingDevices}
        resetMapTrigger={resetMapTrigger}
        theme={theme}
        projection={projection}
        onSelectDevice={(id) => {
          setFocusedDeviceId(id)
          setDialogDeviceId(id)
        }}
      />

      <DeviceSidebar
        devices={visibleDevices}
        focusedDeviceId={focusedDeviceId}
        pendingPowerIds={pendingPowerIds}
        onSelectDevice={(id) => {
          setFocusedDeviceId(id)
          setDialogDeviceId(id)
        }}
        onTogglePower={handleTogglePower}
      />

      <Suspense fallback={null}>
        <DeviceDetailDialog
          device={dialogDevice}
          timeRange={timeRange}
          onClose={() => setDialogDeviceId(null)}
        />
      </Suspense>
    </div>
  )
}
