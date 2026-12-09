import { useEffect, useMemo, useState } from 'react'
import { fetchActiveDevices, subscribeLiveReadings } from './api/devices'
import { DeviceDetailDialog } from './components/DeviceDetailDialog'
import { DeviceSidebar } from './components/DeviceSidebar'
import { LocationToolbar } from './components/LocationToolbar'
import { WorldMap, type Theme } from './components/WorldMap'
import type { Device } from './types/device'

export function App() {
  const [theme, setTheme] = useState<Theme>('light')
  const [devices, setDevices] = useState<Device[]>([])
  const [selectedLocations, setSelectedLocations] = useState<string[]>([])
  const [focusedDeviceId, setFocusedDeviceId] = useState<string | null>(null)
  const [dialogDeviceId, setDialogDeviceId] = useState<string | null>(null)
  const [resetMapTrigger, setResetMapTrigger] = useState(0)

  useEffect(() => {
    const controller = new AbortController()

    fetchActiveDevices(controller.signal)
      .then((initial) => {
        setDevices(initial)
      })
      .catch((err) => {
        if ((err as Error).name !== 'AbortError') {
          console.error('Failed to load initial devices:', err)
        }
      })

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
    })

    return () => {
      controller.abort()
      unsubscribe()
    }
  }, [])

  const activeDevices = useMemo(
    () => devices.filter((d) => d.status === 'active'),
    [devices],
  )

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

  const dialogDevice = useMemo(
    () => devices.find((d) => d.id === dialogDeviceId) ?? null,
    [devices, dialogDeviceId],
  )

  return (
    <div className="dashboard-shell" data-theme={theme}>
      <LocationToolbar
        locations={locationOptions}
        selectedLocations={selectedLocations}
        theme={theme}
        onToggleLocation={handleToggleLocation}
        onClearLocations={handleClearLocations}
        onResetMap={() => {
          setFocusedDeviceId(null)
          setResetMapTrigger((n) => n + 1)
        }}
        onToggleTheme={() =>
          setTheme((prev) => (prev === 'light' ? 'dark' : 'light'))
        }
      />

      <WorldMap
        devices={visibleDevices}
        focusedDeviceId={focusedDeviceId}
        selectedLocations={selectedLocations}
        resetMapTrigger={resetMapTrigger}
        theme={theme}
        onSelectDevice={(id) => {
          setFocusedDeviceId(id)
          setDialogDeviceId(id)
        }}
      />

      <DeviceSidebar
        devices={visibleDevices}
        focusedDeviceId={focusedDeviceId}
        onSelectDevice={(id) => {
          setFocusedDeviceId(id)
          setDialogDeviceId(id)
        }}
      />

      <DeviceDetailDialog
        device={dialogDevice}
        onClose={() => setDialogDeviceId(null)}
      />
    </div>
  )
}
