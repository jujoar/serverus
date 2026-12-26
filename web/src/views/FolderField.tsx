import { useEffect, useState } from 'react'
import { api, errorText, type SetupDefaults } from '../api'

interface Props {
  label: string
  value: string
  onChange: (value: string) => void
}

export default function FolderField({ label, value, onChange }: Props) {
  const [defaults, setDefaults] = useState<SetupDefaults>()
  const [browsing, setBrowsing] = useState(false)
  const [error, setError] = useState('')

  // The helpers are optional (403 from another computer): typing a path still works.
  useEffect(() => void api.setupDefaults().then(setDefaults, () => {}), [])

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
      {found.map((d) => (
        <button
          key={d.path}
          type="button"
          aria-pressed={value === d.path}
          className={`btn flex items-center gap-2 py-2 text-left ${value === d.path ? 'bg-violet-600' : 'bg-zinc-800 hover:bg-zinc-700'}`}
          onClick={() => onChange(d.path)}
        >
          <span className="mr-auto min-w-0 break-all">{d.path}</span>
          <span className="badge">{d.source}</span>
        </button>
      ))}
      {defaults && found.length === 0 && (
        <>
          <button type="button" className="btn-secondary" onClick={() => onChange(defaults.clone_hero_songs_dir)}>
            Use default
          </button>
          <p className="text-sm break-all text-zinc-500">
            {defaults.clone_hero_songs_dir} ({defaults.exists ? 'found' : 'does not exist yet'})
          </p>
        </>
      )}
      <p className="text-sm text-zinc-500">
        Tip: install and launch Clone Hero at least once so Serverus can auto-detect your songs folder.
      </p>
      {error && <p role="alert" className="text-sm text-red-400">{error}</p>}
    </div>
  )
}
