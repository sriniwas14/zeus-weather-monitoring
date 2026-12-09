import { useEffect, useMemo, useRef, useState } from 'react'
import type { MapProjection, Theme } from './WorldMap'

export interface LocationOption {
  locationName: string
  country: string
}

const TIME_PRESETS = [
  { key: '10m', label: 'Last 10m', ms: 10 * 60 * 1000 },
  { key: '1h', label: '1h', ms: 60 * 60 * 1000 },
  { key: '8h', label: '8h', ms: 8 * 60 * 60 * 1000 },
  { key: '1d', label: '1d', ms: 24 * 60 * 60 * 1000 },
  { key: '1w', label: '1w', ms: 7 * 24 * 60 * 60 * 1000 },
] as const

function toLocalDateTimeInput(date: Date): string {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

interface LocationToolbarProps {
  locations: LocationOption[]
  selectedLocations: string[]
  fromTime: string
  toTime: string
  activePreset: string | null
  theme: Theme
  projection: MapProjection
  onToggleLocation: (locationName: string) => void
  onClearLocations: () => void
  onFromChange: (val: string) => void
  onToChange: (val: string) => void
  onSelectPreset: (presetKey: string, fromLocal: string) => void
  onClearTime: () => void
  onResetMap: () => void
  onToggleProjection: () => void
  onToggleTheme: () => void
}

export function LocationToolbar({
  locations,
  selectedLocations,
  fromTime,
  toTime,
  activePreset,
  theme,
  projection,
  onToggleLocation,
  onClearLocations,
  onFromChange,
  onToChange,
  onSelectPreset,
  onClearTime,
  onResetMap,
  onToggleProjection,
  onToggleTheme,
}: LocationToolbarProps) {
  const [query, setQuery] = useState('')
  const [isOpen, setIsOpen] = useState(false)
  const searchBoxRef = useRef<HTMLDivElement | null>(null)

  const filteredLocations = useMemo(() => {
    const q = query.trim().toLowerCase()
    if (!q) return locations
    return locations.filter(
      (loc) =>
        loc.locationName.toLowerCase().includes(q) ||
        loc.country.toLowerCase().includes(q),
    )
  }, [locations, query])

  useEffect(() => {
    function handleOutsideClick(e: MouseEvent) {
      if (searchBoxRef.current && !searchBoxRef.current.contains(e.target as Node)) {
        setIsOpen(false)
      }
    }
    document.addEventListener('mousedown', handleOutsideClick)
    return () => document.removeEventListener('mousedown', handleOutsideClick)
  }, [])

  return (
    <header className="top-toolbar">
      <div className="toolbar-left">
        <div className="brand-badge">
          <span className="brand-dot" />
          <span className="brand-name">Zeus</span>
        </div>

        <div className="location-search" ref={searchBoxRef}>
          <div className="search-input-wrap">
            <svg
              className="search-icon"
              viewBox="0 0 20 20"
              fill="none"
              aria-hidden="true"
            >
              <path
                d="M14.5 14.5L18 18M16.5 9.5a7 7 0 1 1-14 0 7 7 0 0 1 14 0Z"
                stroke="currentColor"
                strokeWidth="1.75"
                strokeLinecap="round"
              />
            </svg>
            <input
              type="text"
              className="search-input"
              placeholder="Search locations..."
              value={query}
              onFocus={() => setIsOpen(true)}
              onChange={(e) => {
                setQuery(e.target.value)
                setIsOpen(true)
              }}
              aria-label="Search locations"
            />
            {selectedLocations.length > 0 && (
              <button
                type="button"
                className="clear-btn"
                onClick={onClearLocations}
              >
                Clear ({selectedLocations.length})
              </button>
            )}
          </div>

          {isOpen && (
            <div className="search-dropdown" role="listbox" aria-multiselectable="true">
              {filteredLocations.length === 0 ? (
                <div className="dropdown-empty">No matching locations</div>
              ) : (
                filteredLocations.map((loc) => {
                  const selected = selectedLocations.includes(loc.locationName)
                  return (
                    <button
                      key={loc.locationName}
                      type="button"
                      role="option"
                      aria-selected={selected}
                      className={`dropdown-item ${selected ? 'is-selected' : ''}`}
                      onClick={() => onToggleLocation(loc.locationName)}
                    >
                      <span className={`checkbox-box ${selected ? 'is-checked' : ''}`}>
                        {selected && (
                          <svg viewBox="0 0 12 12" fill="none" aria-hidden="true">
                            <path
                              d="M2.5 6.2 5 8.7 9.5 3.5"
                              stroke="currentColor"
                              strokeWidth="1.8"
                              strokeLinecap="round"
                              strokeLinejoin="round"
                            />
                          </svg>
                        )}
                      </span>
                      <span className="dropdown-loc-name">{loc.locationName}</span>
                      <span className="dropdown-country">{loc.country}</span>
                    </button>
                  )
                })
              )}
            </div>
          )}
        </div>

        <div className="time-filter-bar" role="group" aria-label="Time range filter">
          <div className="time-presets">
            {TIME_PRESETS.map((preset) => (
              <button
                key={preset.key}
                type="button"
                className={`time-preset-btn ${activePreset === preset.key ? 'is-active' : ''}`}
                onClick={() => {
                  const fromLocal = toLocalDateTimeInput(new Date(Date.now() - preset.ms))
                  onSelectPreset(preset.key, fromLocal)
                }}
              >
                {preset.label}
              </button>
            ))}
          </div>

          <label className="time-input-group">
            <span className="time-input-label">From</span>
            <input
              type="datetime-local"
              className="time-input"
              value={fromTime}
              onChange={(e) => onFromChange(e.target.value)}
              aria-label="From date and time"
            />
          </label>

          <label className="time-input-group">
            <span className="time-input-label">To</span>
            <input
              type="datetime-local"
              className="time-input"
              value={toTime}
              onChange={(e) => onToChange(e.target.value)}
              aria-label="To date and time"
            />
          </label>

          {(fromTime || toTime) && (
            <button
              type="button"
              className="clear-btn"
              onClick={onClearTime}
            >
              Clear
            </button>
          )}
        </div>

        {selectedLocations.length > 0 && (
          <div className="selected-chips" aria-label="Selected locations">
            {selectedLocations.map((loc) => (
              <span key={loc} className="location-chip">
                {loc}
                <button
                  type="button"
                  className="chip-remove"
                  onClick={() => onToggleLocation(loc)}
                  aria-label={`Remove ${loc}`}
                >
                  ×
                </button>
              </span>
            ))}
          </div>
        )}
      </div>

      <div className="toolbar-right">
        <button
          type="button"
          className="theme-toggle"
          onClick={onToggleProjection}
          aria-label={`Switch to ${projection === 'globe' ? 'flat' : 'globe'} view`}
          title={`Switch to ${projection === 'globe' ? 'flat' : 'globe'} view`}
        >
          <span>{projection === 'globe' ? 'Flat Map' : 'Globe'}</span>
        </button>

        <button
          type="button"
          className="theme-toggle"
          onClick={onResetMap}
          aria-label="Show full world map"
          title="Show full world map"
        >
          <svg viewBox="0 0 20 20" fill="none" aria-hidden="true">
            <circle cx="10" cy="10" r="7.5" stroke="currentColor" strokeWidth="1.6" />
            <path
              d="M2.8 10h14.4M10 2.5c2.2 2.1 3.3 4.6 3.3 7.5S12.2 15.4 10 17.5M10 2.5C7.8 4.6 6.7 7.1 6.7 10s1.1 5.4 3.3 7.5"
              stroke="currentColor"
              strokeWidth="1.5"
              strokeLinecap="round"
            />
          </svg>
          <span>Show Full Map</span>
        </button>

        <button
          type="button"
          className="theme-toggle"
          onClick={onToggleTheme}
          aria-label={`Switch to ${theme === 'light' ? 'dark' : 'light'} theme`}
          title={`Switch to ${theme === 'light' ? 'dark' : 'light'} theme`}
        >
          {theme === 'light' ? (
            <svg viewBox="0 0 20 20" fill="none" aria-hidden="true">
              <path
                d="M16.5 12.2A6.8 6.8 0 0 1 7.8 3.5a7 7 0 1 0 8.7 8.7Z"
                stroke="currentColor"
                strokeWidth="1.6"
                strokeLinejoin="round"
              />
            </svg>
          ) : (
            <svg viewBox="0 0 20 20" fill="none" aria-hidden="true">
              <circle cx="10" cy="10" r="3.6" stroke="currentColor" strokeWidth="1.6" />
              <path
                d="M10 2.2v1.6M10 16.2v1.6M2.2 10h1.6M16.2 10h1.6M4.5 4.5l1.1 1.1M14.4 14.4l1.1 1.1M15.5 4.5l-1.1 1.1M5.6 14.4l-1.1 1.1"
                stroke="currentColor"
                strokeWidth="1.6"
                strokeLinecap="round"
              />
            </svg>
          )}
          <span>{theme === 'light' ? 'Dark' : 'Light'}</span>
        </button>
      </div>
    </header>
  )
}
