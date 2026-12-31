import { useEffect, useState } from 'react'
import { api, errorText, type IniField, type SongIni } from '../api'
import { t, type Key } from '../i18n'
import { songKey, stopItem } from './player'

export const INI_FIELDS: readonly IniField[] = ['name', 'artist', 'album', 'genre', 'year', 'charter', 'song_length', 'preview_start_time', 'delay', 'loading_phrase']

// The lowest each number may be; a song.ini says -1 for an unset preview.
export const NUMBERS: Partial<Record<IniField, number>> = { song_length: 0, preview_start_time: -1, delay: -Infinity }

export const fieldLabel = (field: IniField): Key =>
  field === 'artist' || field === 'album' || field === 'genre' || field === 'charter' ? `search.field.${field}` : `edit.${field}`

export type Field = IniField | 'folder'
export type Values = Record<Field, string>

const valuesOf = (ini: SongIni): Values => ({ ...ini.fields, folder: ini.file_path })

/** What is wrong with the values, as keys, so that they follow the language. */
function check(values: Values, changed: IniField[]) {
  const wrong: Partial<Record<Field, Key>> = {}
  for (const field of changed) {
    const value = values[field].trim()
    const lowest = NUMBERS[field]
    if ((field === 'name' || field === 'artist') && !value) wrong[field] = 'edit.required'
    else if (lowest !== undefined && value && !(/^-?\d+$/.test(value) && Number(value) >= lowest)) wrong[field] = 'edit.number'
  }
  if (!values.folder.trim()) wrong.folder = 'edit.folderRequired'
  return wrong
}

/** The editor of one song: its song.ini and its folder. */
export function useSongIni(songId: number, onSaved: () => void) {
  const [ini, setIni] = useState<SongIni>()
  const [values, setValues] = useState<Values>()
  const [wrong, setWrong] = useState<Partial<Record<Field, Key>>>({})
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState<{ key: Key; path: string }>()

  function show(next: SongIni) {
    setIni(next)
    setValues(valuesOf(next))
  }

  useEffect(() => {
    api.songIni(songId).then(show, (e) => setError(errorText(e)))
  }, [songId])

  function change(field: Field, value: string) {
    setValues((old) => old && { ...old, [field]: value })
    setWrong((old) => ({ ...old, [field]: undefined }))
    setNotice(undefined)
  }

  /** Saves what changed. Returns the first field that is not valid, if any. */
  async function save(): Promise<Field | undefined> {
    if (!ini || !values || busy) return
    const changed = INI_FIELDS.filter((field) => values[field].trim() !== ini.fields[field])
    const moved = values.folder.trim() !== ini.file_path
    const problems = check(values, changed)
    setWrong(problems)
    setError('')
    setNotice(undefined)
    const first = ([...INI_FIELDS, 'folder'] as const).find((field) => problems[field])
    if (first) return first
    if (!changed.length && !moved) {
      setNotice({ key: 'edit.unchanged', path: '' })
      return
    }
    setBusy(true)
    stopItem(songKey(songId)) // Windows does not rename a folder that is being read
    let saved = false
    try {
      let current = ini
      if (changed.length) {
        current = await api.saveSongIni(songId, Object.fromEntries(changed.map((f) => [f, values[f].trim()])), ini.file_hash)
        saved = true
        setIni(current)
        setValues({ ...valuesOf(current), folder: values.folder })
      }
      if (moved) {
        const { file_path } = await api.moveSong(songId, values.folder.trim())
        saved = true
        show({ ...current, file_path })
        setNotice({ key: 'edit.moved', path: file_path })
      } else {
        setNotice({ key: 'edit.saved', path: '' })
      }
    } catch (e) {
      setError(errorText(e))
    } finally {
      setBusy(false)
      if (saved) onSaved()
    }
  }

  return { ini, values, wrong, change, save, busy, error, notice: notice ? t(notice.key, { path: notice.path }) : '' }
}
