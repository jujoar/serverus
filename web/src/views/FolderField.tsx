import { useState } from 'react'
import { api, errorText, type SetupDefaults, type SongDir } from '../api'
import ErrorBanner from '../components/ErrorBanner'

const SOURCES: Record<SongDir['source'], string> = { common: 'Detected', 'settings.ini': 'settings.ini', registry: 'Registry' }

interface Props {
  label: string
  value: string
  onChange: (value: string) => void
  defaults?: SetupDefaults
}

export default function FolderField({ label, value, onChange, defaults }: Props) {
  const [browsing, setBrowsing] = useState(false)
  const [error, setError] = useState('')

  const found = defaults?.detected_dirs.filter((d) => d.exists) ?? []

  async function browse() {
    setBrowsing(true)
    setError('')
    try {
      const picked = await api.browseFolder()
      if (!picked.cancelled) onChange(picked.path)
    } catch (e) {
      setError(errorText(e))
    } finally {
      setBrowsing(false)
    }
  }

  return (
    <div className="flex flex-col gap-2">
      <label htmlFor="songs-dir" className="text-sm font-semibold">{label}</label>
      <div className="flex flex-col gap-2 sm:flex-row">
        <input id="songs-dir" className="input" required placeholder="Full path to your songs folder" value={value} onChange={(e) => onChange(e.target.value)} />
        {defaults?.browse_supported && (
          <button type="button" className="btn-secondary whitespace-nowrap" disabled={browsing} onClick={() => void browse()}>
            {browsing ? 'Waiting…' : 'Browse...'}
          </button>
        )}
      </div>
      {found.length > 0 && <p className="text-sm text-muted">Detected Clone Hero folders</p>}
      {found.map((d) => (
        <button
          key={d.path}
          type="button"
          aria-pressed={value === d.path}
          className="btn-toggle flex items-center gap-2"
          onClick={() => onChange(d.path)}
        >
          <span className="mr-auto min-w-0 break-all">{d.path}</span>
          <span className="badge normal-case">{SOURCES[d.source]}</span>
        </button>
      ))}
      {defaults && found.length === 0 && (
        <p className="text-sm text-muted">
          No Clone Hero songs folder was detected. Install and launch Clone Hero at least once so Serverus can
          auto-detect it{defaults.browse_supported ? ', or choose a folder manually with Browse...' : ', or type its full path.'}
        </p>
      )}
      <ErrorBanner message={error} onDismiss={() => setError('')} />
    </div>
  )
}
