import type { Device } from '../types/device'

interface DeviceSidebarProps {
  devices: Device[]
  focusedDeviceId: string | null
  onSelectDevice: (deviceId: string) => void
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
  onSelectDevice,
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
            return (
              <button
                key={device.id}
                type="button"
                className={`device-card ${isFocused ? 'is-focused' : ''}`}
                onClick={() => onSelectDevice(device.id)}
              >
                <div className="device-card-top">
                  <span className="device-id">
                    <span className="device-status-dot" />
                    {device.id}
                  </span>
                  <span className={`device-temp ${getTempTone(device.temperatureC)}`}>
                    {device.temperatureC.toFixed(1)}°C
                  </span>
                </div>
                <div className="device-location">
                  {device.locationName}
                  {device.country ? `, ${device.country}` : ''}
                  {typeof device.humidityPct === 'number' ? ` · ${device.humidityPct.toFixed(1)}% RH` : ''}
                </div>
              </button>
            )
          })
        )}
      </div>
    </aside>
  )
}
