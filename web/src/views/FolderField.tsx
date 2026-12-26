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
      <label htmlFor="songs-dir">{label}</label>
      <div className="flex gap-2">
        <input id="songs-dir" className="input" required placeholder="C:\Users\...\Documents\Clone Hero\Songs" value={value} onChange={(e) => onChange(e.target.value)} />
        {defaults?.browse_supported && (
          <button type="button" className="btn-secondary whitespace-nowrap" disabled={browsing} onClick={() => void browse()}>
            {browsing ? 'Waiting…' : 'Browse...'}
          </button>
        )}
      </div>
      {found.length === 1 && value === found[0].path && <p className="text-sm text-muted">Auto-detected</p>}
      {found.length > 1 && <h2 className="font-semibold">Detected Clone Hero folders</h2>}
      {found.length > 1 && found.map((d) => (
        <button
          key={d.path}
          type="button"
          aria-pressed={value === d.path}
          className={`btn flex items-center gap-2 py-2 text-left ${value === d.path ? 'bg-accent text-white' : 'bg-surface-hover hover:bg-line'}`}
          onClick={() => onChange(d.path)}
        >
          <span className="mr-auto min-w-0 break-all">{d.path}</span>
          <span className="badge normal-case">{SOURCES[d.source]}</span>
        </button>
      ))}
      {defaults && found.length === 0 && (
        <>
          <button type="button" className="btn-secondary" onClick={() => onChange(defaults.clone_hero_songs_dir)}>
            Use default
          </button>
          <p className="text-sm break-all text-muted">
            {defaults.clone_hero_songs_dir} ({defaults.exists ? 'found' : 'does not exist yet'})
          </p>
          <p className="text-sm text-muted">
            Tip: install and launch Clone Hero at least once so Serverus can auto-detect your songs folder.
          </p>
        </>
      )}
      <ErrorBanner message={error} onDismiss={() => setError('')} />
    </div>
  )
}
