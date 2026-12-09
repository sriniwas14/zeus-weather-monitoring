import { useEffect, useMemo, useRef, useState } from 'react'
import { fetchActiveDevices, setDevicePower, subscribeLiveReadings, type TimeRangeFilter } from './api/devices'
import { DeviceDetailDialog } from './components/DeviceDetailDialog'
import { DeviceSidebar } from './components/DeviceSidebar'
import { LocationToolbar } from './components/LocationToolbar'
import { WorldMap, type MapProjection, type Theme } from './components/WorldMap'
import type { Device } from './types/device'

export function App() {
  const [theme, setTheme] = useState<Theme>('light')
  const [projection, setProjection] = useState<MapProjection>('mercator')
  const [devices, setDevices] = useState<Device[]>([])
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
        setDevices(initial)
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

    const unsubscribe = subscribeLiveReadings((incoming) => {
      setDevices((prev) => {
        const idx = prev.findIndex((d) => d.id === incoming.id)
        if (idx === -1) {
          return [incoming, ...prev]
        }
        const next = [...prev]
        next[idx] = incoming
        return next
      })

      setPulsingDevices((prev) => ({
        ...prev,
        [incoming.id]: (prev[incoming.id] ?? 0) + 1,
      }))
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
      setDevices((prev) => {
        let changed = false
        const next = prev.map((d) => {
          const ts = new Date(d.updatedAt).getTime()
          if (d.status === 'active' && !Number.isNaN(ts) && ts < cutoff) {
            changed = true
            return { ...d, status: 'offline' as const }
          }
          return d
        })
        return changed ? next : prev
      })
    }, 15_000)

    return () => window.clearInterval(interval)
  }, [timeRange.to])

  const activeDevices = useMemo(() => devices, [devices])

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
      setDevices((prev) =>
        prev.map((d) =>
          d.id === deviceId
            ? { ...d, status: nextEnabled ? 'active' : 'offline' }
            : d,
        ),
      )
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

  const dialogDevice = useMemo(
    () => devices.find((d) => d.id === dialogDeviceId) ?? null,
    [devices, dialogDeviceId],
  )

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

      <DeviceDetailDialog
        device={dialogDevice}
        timeRange={timeRange}
        onClose={() => setDialogDeviceId(null)}
      />
    </div>
  )
}
