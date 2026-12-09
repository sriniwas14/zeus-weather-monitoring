import { useEffect, useRef, useState } from 'react'

export type MapTerrain =
  | 'satellite'
  | 'voyager'
  | 'positron'
  | 'topographic'
  | 'relief'
  | 'dark-matter'
  | 'auto'

export interface TerrainOption {
  value: MapTerrain
  label: string
  subtitle: string
  swatch: string
}

export const TERRAIN_OPTIONS: TerrainOption[] = [
  {
    value: 'satellite',
    label: 'Satellite',
    subtitle: 'True-color imagery',
    swatch: 'linear-gradient(135deg, #1e3a5f 0%, #2d5a3f 55%, #8b7355 100%)',
  },
  {
    value: 'voyager',
    label: 'Voyager',
    subtitle: 'Clean vector map',
    swatch: 'linear-gradient(135deg, #e2e8f0 0%, #bfdbfe 55%, #bbf7d0 100%)',
  },
  {
    value: 'positron',
    label: 'Positron',
    subtitle: 'Minimal light',
    swatch: 'linear-gradient(135deg, #f8fafc 0%, #e2e8f0 100%)',
  },
  {
    value: 'topographic',
    label: 'Topographic',
    subtitle: 'Contours & trails',
    swatch: 'linear-gradient(135deg, #ecfccb 0%, #fde68a 55%, #bae6fd 100%)',
  },
  {
    value: 'relief',
    label: 'Shaded Relief',
    subtitle: 'Physical elevation',
    swatch: 'linear-gradient(135deg, #cbd5e1 0%, #94a3b8 55%, #64748b 100%)',
  },
  {
    value: 'dark-matter',
    label: 'Dark Matter',
    subtitle: 'High-contrast dark',
    swatch: 'linear-gradient(135deg, #0f172a 0%, #1e293b 60%, #334155 100%)',
  },
  {
    value: 'auto',
    label: 'Default (Theme)',
    subtitle: 'Follows Light / Dark',
    swatch: 'linear-gradient(135deg, #f8fafc 0%, #f8fafc 50%, #0f172a 50%, #0f172a 100%)',
  },
]

interface TerrainPickerProps {
  value: MapTerrain
  onChange: (terrain: MapTerrain) => void
}

export function TerrainPicker({ value, onChange }: TerrainPickerProps) {
  const [open, setOpen] = useState(false)
  const containerRef = useRef<HTMLDivElement | null>(null)

  const current = TERRAIN_OPTIONS.find((o) => o.value === value) ?? TERRAIN_OPTIONS[0]

  useEffect(() => {
    if (!open) return
    const handleOutside = (e: MouseEvent) => {
      if (containerRef.current && !containerRef.current.contains(e.target as Node)) {
        setOpen(false)
      }
    }
    const handleKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setOpen(false)
    }
    document.addEventListener('mousedown', handleOutside)
    window.addEventListener('keydown', handleKey)
    return () => {
      document.removeEventListener('mousedown', handleOutside)
      window.removeEventListener('keydown', handleKey)
    }
  }, [open])

  return (
    <div className="terrain-picker" ref={containerRef}>
      {open && (
        <div className="terrain-menu" role="listbox" aria-label="Map terrain options">
          {TERRAIN_OPTIONS.map((opt) => {
            const selected = opt.value === value
            return (
              <button
                key={opt.value}
                type="button"
                role="option"
                aria-selected={selected}
                className={`terrain-option ${selected ? 'is-selected' : ''}`}
                onClick={() => {
                  onChange(opt.value)
                  setOpen(false)
                }}
              >
                <span
                  className="terrain-swatch"
                  style={{ background: opt.swatch }}
                  aria-hidden="true"
                />
                <span className="terrain-option-text">
                  <span className="terrain-option-label">{opt.label}</span>
                  <span className="terrain-option-sub">{opt.subtitle}</span>
                </span>
                {selected && (
                  <svg className="terrain-check" viewBox="0 0 16 16" fill="none" aria-hidden="true">
                    <path
                      d="M3.5 8.5 6.5 11.5 12.5 4.5"
                      stroke="currentColor"
                      strokeWidth="1.8"
                      strokeLinecap="round"
                      strokeLinejoin="round"
                    />
                  </svg>
                )}
              </button>
            )
          })}
        </div>
      )}

      <button
        type="button"
        className={`terrain-trigger ${open ? 'is-open' : ''}`}
        onClick={() => setOpen((prev) => !prev)}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-label="Select map terrain"
      >
        <span
          className="terrain-swatch is-mini"
          style={{ background: current.swatch }}
          aria-hidden="true"
        />
        <span className="terrain-trigger-label">{current.label}</span>
        <svg className="terrain-chevron" viewBox="0 0 16 16" fill="none" aria-hidden="true">
          <path
            d="M4.5 9.5 8 6l3.5 3.5"
            stroke="currentColor"
            strokeWidth="1.6"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </svg>
      </button>
    </div>
  )
}
