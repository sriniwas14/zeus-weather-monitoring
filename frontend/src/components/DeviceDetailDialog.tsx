import { useEffect, useMemo, useState } from 'react'
import {
  createColumnHelper,
  flexRender,
  getCoreRowModel,
  getSortedRowModel,
  type SortingState,
  useReactTable,
} from '@tanstack/react-table'
import {
  CartesianGrid,
  Legend,
  Line,
  LineChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts'
import { fetchDeviceReadings, subscribeLiveReadings, type TimeRangeFilter } from '../api/devices'
import type { Device, SensorReading } from '../types/device'

interface DeviceDetailDialogProps {
  device: Device | null
  timeRange?: TimeRangeFilter
  onClose: () => void
}

type DetailTab = 'graph' | 'table'

const columnHelper = createColumnHelper<SensorReading>()

function formatTimeShort(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit' })
}

function formatDateTime(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleString()
}

function mergeReadings(existing: SensorReading[], incoming: SensorReading[]): SensorReading[] {
  const map = new Map<string, SensorReading>()
  for (const r of existing) {
    map.set(`${r.updatedAt}:${r.sequenceNo}`, r)
  }
  for (const r of incoming) {
    map.set(`${r.updatedAt}:${r.sequenceNo}`, r)
  }
  return Array.from(map.values())
    .sort((a, b) => new Date(b.updatedAt).getTime() - new Date(a.updatedAt).getTime())
    .slice(0, 1000)
}

export function DeviceDetailDialog({ device, timeRange, onClose }: DeviceDetailDialogProps) {
  const [activeTab, setActiveTab] = useState<DetailTab>('graph')
  const [readings, setReadings] = useState<SensorReading[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [sorting, setSorting] = useState<SortingState>([
    { id: 'updatedAt', desc: true },
  ])

  const deviceId = device?.id ?? null

  useEffect(() => {
    if (!deviceId) return

    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        onClose()
      }
    }
    window.addEventListener('keydown', handleKeyDown)
    return () => window.removeEventListener('keydown', handleKeyDown)
  }, [deviceId, onClose])

  useEffect(() => {
    if (!deviceId) {
      setReadings([])
      return
    }

    const controller = new AbortController()
    setReadings([])
    setLoading(true)
    setError(null)

    const effectiveRange: TimeRangeFilter = timeRange?.from
      ? timeRange
      : {
          ...timeRange,
          from: new Date(Date.now() - 60 * 60 * 1000).toISOString(),
        }

    fetchDeviceReadings(deviceId, 1000, effectiveRange, controller.signal)
      .then((rows) => {
        setReadings((prev) => mergeReadings(prev, rows))
      })
      .catch((err) => {
        if ((err as Error).name !== 'AbortError') {
          setError((err as Error).message || 'Failed to load readings')
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          setLoading(false)
        }
      })

    const unsubscribe = timeRange?.to
      ? () => {}
      : subscribeLiveReadings((incomingList) => {
          const nextPoints: SensorReading[] = []
          for (const incoming of incomingList) {
            if (typeof incoming.humidityPct !== 'number') continue
            nextPoints.push({
              id: incoming.id,
              updatedAt: incoming.updatedAt,
              sequenceNo: incoming.sequenceNo ?? 0,
              temperatureC: incoming.temperatureC,
              humidityPct: incoming.humidityPct,
              lat: incoming.lat,
              lng: incoming.lng,
            })
          }
          if (nextPoints.length > 0) {
            setReadings((prev) => mergeReadings(prev, nextPoints))
          }
        }, deviceId)

    return () => {
      controller.abort()
      unsubscribe()
    }
  }, [deviceId, timeRange?.from, timeRange?.to])

  const chartData = useMemo(() => {
    return [...readings]
      .sort((a, b) => new Date(a.updatedAt).getTime() - new Date(b.updatedAt).getTime())
      .map((r) => ({
        ...r,
        timeLabel: formatTimeShort(r.updatedAt),
        tempRounded: Number(r.temperatureC.toFixed(2)),
        humidityRounded: Number(r.humidityPct.toFixed(2)),
      }))
  }, [readings])

  const columns = useMemo(
    () => [
      columnHelper.accessor('updatedAt', {
        header: 'Timestamp',
        cell: (info) => formatDateTime(info.getValue()),
      }),
      columnHelper.accessor('sequenceNo', {
        header: 'Seq #',
        cell: (info) => info.getValue(),
      }),
      columnHelper.accessor('temperatureC', {
        header: 'Temp (°C)',
        cell: (info) => `${info.getValue().toFixed(2)}°C`,
      }),
      columnHelper.accessor('humidityPct', {
        header: 'Humidity (%)',
        cell: (info) => `${info.getValue().toFixed(2)}%`,
      }),
      columnHelper.accessor('lat', {
        header: 'Latitude',
        cell: (info) => {
          const val = info.getValue()
          return typeof val === 'number' ? val.toFixed(4) : '—'
        },
      }),
      columnHelper.accessor('lng', {
        header: 'Longitude',
        cell: (info) => {
          const val = info.getValue()
          return typeof val === 'number' ? val.toFixed(4) : '—'
        },
      }),
    ],
    [],
  )

  const table = useReactTable({
    data: readings,
    columns,
    state: { sorting },
    onSortingChange: setSorting,
    getCoreRowModel: getCoreRowModel(),
    getSortedRowModel: getSortedRowModel(),
  })

  if (!device) return null

  const locationLabel = device.country
    ? `${device.locationName}, ${device.country}`
    : device.locationName

  return (
    <div
      className="device-dialog-backdrop"
      role="presentation"
      onClick={(e) => {
        if (e.target === e.currentTarget) onClose()
      }}
    >
      <section
        className="device-dialog"
        role="dialog"
        aria-modal="true"
        aria-labelledby="device-dialog-title"
      >
        <header className="device-dialog-header">
          <div className="device-dialog-title-row">
            <div className="device-dialog-identity">
              <h2 id="device-dialog-title" className="device-dialog-name">
                {device.id}
              </h2>
              <span className={`device-dialog-status is-${device.status}`}>
                {device.status}
              </span>
            </div>
            <button
              type="button"
              className="device-dialog-close"
              onClick={onClose}
              aria-label="Close device details"
            >
              ×
            </button>
          </div>

          <div className="device-dialog-details">
            <div className="detail-chip">
              <span className="detail-label">Location</span>
              <span className="detail-value">{locationLabel}</span>
            </div>
            <div className="detail-chip">
              <span className="detail-label">Coordinates</span>
              <span className="detail-value">
                {device.lat.toFixed(4)}, {device.lng.toFixed(4)}
              </span>
            </div>
            <div className="detail-chip">
              <span className="detail-label">Temperature</span>
              <span className="detail-value">{device.temperatureC.toFixed(2)}°C</span>
            </div>
            <div className="detail-chip">
              <span className="detail-label">Humidity</span>
              <span className="detail-value">
                {typeof device.humidityPct === 'number'
                  ? `${device.humidityPct.toFixed(2)}%`
                  : '—'}
              </span>
            </div>
            <div className="detail-chip">
              <span className="detail-label">Last Updated</span>
              <span className="detail-value">{formatDateTime(device.updatedAt)}</span>
            </div>
          </div>

          <div className="device-dialog-tabs" role="tablist" aria-label="Device data views">
            <button
              type="button"
              role="tab"
              aria-selected={activeTab === 'graph'}
              className={`dialog-tab ${activeTab === 'graph' ? 'is-active' : ''}`}
              onClick={() => setActiveTab('graph')}
            >
              Graph
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={activeTab === 'table'}
              className={`dialog-tab ${activeTab === 'table' ? 'is-active' : ''}`}
              onClick={() => setActiveTab('table')}
            >
              Table
            </button>
          </div>
        </header>

        <div className="device-dialog-body">
          {loading && readings.length === 0 ? (
            <div className="dialog-state-msg">Loading readings…</div>
          ) : error && readings.length === 0 ? (
            <div className="dialog-state-msg is-error">{error}</div>
          ) : readings.length === 0 ? (
            <div className="dialog-state-msg">No historical readings found for this device.</div>
          ) : activeTab === 'graph' ? (
            <div className="dialog-chart-wrap">
              <ResponsiveContainer width="100%" height="100%">
                <LineChart data={chartData} margin={{ top: 12, right: 20, left: 4, bottom: 8 }}>
                  <CartesianGrid strokeDasharray="3 3" stroke="var(--border)" />
                  <XAxis
                    dataKey="timeLabel"
                    tick={{ fill: 'var(--text-muted)', fontSize: 12 }}
                    stroke="var(--border)"
                    minTickGap={24}
                  />
                  <YAxis
                    yAxisId="temp"
                    tick={{ fill: 'var(--text-muted)', fontSize: 12 }}
                    stroke="var(--border)"
                    unit="°C"
                    domain={['auto', 'auto']}
                  />
                  <YAxis
                    yAxisId="hum"
                    orientation="right"
                    tick={{ fill: 'var(--text-muted)', fontSize: 12 }}
                    stroke="var(--border)"
                    unit="%"
                    domain={[0, 100]}
                  />
                  <Tooltip
                    contentStyle={{
                      background: 'var(--surface-solid)',
                      border: '1px solid var(--border)',
                      borderRadius: '10px',
                      color: 'var(--text-primary)',
                    }}
                  />
                  <Legend />
                  <Line
                    yAxisId="temp"
                    type="monotone"
                    dataKey="tempRounded"
                    name="Temperature (°C)"
                    stroke="#f97316"
                    strokeWidth={2.2}
                    dot={false}
                    isAnimationActive={false}
                  />
                  <Line
                    yAxisId="hum"
                    type="monotone"
                    dataKey="humidityRounded"
                    name="Humidity (%)"
                    stroke="#0ea5e9"
                    strokeWidth={2.2}
                    dot={false}
                    isAnimationActive={false}
                  />
                </LineChart>
              </ResponsiveContainer>
            </div>
          ) : (
            <div className="dialog-table-wrap">
              <table className="readings-table">
                <thead>
                  {table.getHeaderGroups().map((headerGroup) => (
                    <tr key={headerGroup.id}>
                      {headerGroup.headers.map((header) => {
                        const sorted = header.column.getIsSorted()
                        return (
                          <th key={header.id}>
                            <button
                              type="button"
                              className="table-sort-btn"
                              onClick={header.column.getToggleSortingHandler()}
                            >
                              <span>
                                {flexRender(
                                  header.column.columnDef.header,
                                  header.getContext(),
                                )}
                              </span>
                              <span className="sort-indicator" aria-hidden="true">
                                {sorted === 'asc' ? '▲' : sorted === 'desc' ? '▼' : '⇅'}
                              </span>
                            </button>
                          </th>
                        )
                      })}
                    </tr>
                  ))}
                </thead>
                <tbody>
                  {table.getRowModel().rows.map((row) => (
                    <tr key={row.id}>
                      {row.getVisibleCells().map((cell) => (
                        <td key={cell.id}>
                          {flexRender(cell.column.columnDef.cell, cell.getContext())}
                        </td>
                      ))}
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </section>
    </div>
  )
}
