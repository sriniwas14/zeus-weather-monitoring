import type { Device } from '../types/device'

interface DeviceSidebarProps {
  devices: Device[]
  focusedDeviceId: string | null
  pendingPowerIds?: Record<string, boolean>
  onSelectDevice: (deviceId: string) => void
  onTogglePower: (deviceId: string, nextEnabled: boolean) => void
}

function getTempTone(tempC: number): string {
  if (tempC <= 5) return 'tone-cold'
  if (tempC <= 20) return 'tone-mild'
  if (tempC <= 27) return 'tone-warm'
  return 'tone-hot'
}

export function DeviceSidebar({
  devices,
  focusedDeviceId,
  pendingPowerIds,
  onSelectDevice,
  onTogglePower,
}: DeviceSidebarProps) {
  return (
    <aside className="device-sidebar" aria-label="Active devices">
      <div className="sidebar-header">
        <h2 className="sidebar-title">Active Devices</h2>
        <span className="sidebar-count">{devices.length}</span>
      </div>

      <div className="sidebar-list">
        {devices.length === 0 ? (
          <div className="sidebar-empty">No active devices for selected locations.</div>
        ) : (
          devices.map((device) => {
            const isFocused = device.id === focusedDeviceId
            const isOffline = device.status === 'offline'
            const isPending = Boolean(pendingPowerIds?.[device.id])
            return (
              <div
                key={device.id}
                role="button"
                tabIndex={0}
                className={`device-card ${isFocused ? 'is-focused' : ''} ${isOffline ? 'is-offline' : ''}`}
                onClick={() => onSelectDevice(device.id)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter' || e.key === ' ') {
                    e.preventDefault()
                    onSelectDevice(device.id)
                  }
                }}
              >
                <div className="device-card-top">
                  <span className="device-id">
                    {isOffline ? (
                      <svg
                        className="skull-icon"
                        viewBox="0 0 24 24"
                        fill="currentColor"
                        aria-hidden="true"
                      >
                        <path d="M12 2C7.03 2 3 5.8 3 10.5c0 2.9 1.54 5.45 3.9 6.98V20a1 1 0 0 0 1 1h1.5v-2h1.5v2h2.2v-2h1.5v2H16a1 1 0 0 0 1-1v-2.52C19.46 15.95 21 13.4 21 10.5 21 5.8 16.97 2 12 2Zm-3.25 10.5a1.75 1.75 0 1 1 0-3.5 1.75 1.75 0 0 1 0 3.5Zm6.5 0a1.75 1.75 0 1 1 0-3.5 1.75 1.75 0 0 1 0 3.5Z" />
                      </svg>
                    ) : (
                      <span className="device-status-dot" />
                    )}
                    {device.id}
                  </span>
                  <span className={`device-temp ${getTempTone(device.temperatureC)}`}>
                    {device.temperatureC.toFixed(1)}°C
                  </span>
                </div>
                <div className="device-card-bottom">
                  <div className="device-location">
                    {device.locationName}
                    {device.country ? `, ${device.country}` : ''}
                    {typeof device.humidityPct === 'number' ? ` · ${device.humidityPct.toFixed(1)}% RH` : ''}
                  </div>
                  <button
                    type="button"
                    disabled={isPending}
                    className={`power-toggle-btn ${isOffline ? 'is-off' : 'is-on'}`}
                    onClick={(e) => {
                      e.stopPropagation()
                      onTogglePower(device.id, isOffline)
                    }}
                  >
                    {isOffline ? 'Turn On' : 'Turn Off'}
                  </button>
                </div>
              </div>
            )
          })
        )}
      </div>
    </aside>
  )
}
