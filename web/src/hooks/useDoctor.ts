import { useEffect, useState } from 'react'
import { api, codeText, errorText, type DeleteMode, type DoctorReport, type Removal } from '../api'
import { t } from '../i18n'
import { stop } from './player'
import { setSelecting } from './useBatch'

const PER_REQUEST = 100 // what the server takes at once
const SHOWN_FAILURES = 3

export type DoctorTab = 'duplicates' | 'broken'

interface Outcome {
  mode: DeleteMode
  deleted: number
  failed: Removal[]
}

function describe({ mode, deleted, failed }: Outcome) {
  const done = deleted ? t(mode === 'recycle' ? 'doctor.deletedRecycle' : 'doctor.deletedPermanent', { count: deleted }) : ''
  if (!failed.length) return done
  const why = failed.slice(0, SHOWN_FAILURES).map((r) => `${r.path}: ${codeText(r.code ?? '') ?? r.code}`)
  return [done, t('doctor.failed', { count: failed.length }), ...why].filter(Boolean).join(' ')
}

/** The Library Doctor: a scan on demand, what is picked in it and its deletion. */
export function useDoctor() {
  const [report, setReport] = useState<DoctorReport>()
  const [tab, setTab] = useState<DoctorTab>('duplicates')
  const [scanning, setScanning] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [outcome, setOutcome] = useState<Outcome>()
  const [picked, setPicked] = useState<ReadonlySet<string>>(new Set())
  const [doomed, setDoomed] = useState<{ paths: string[]; mode: DeleteMode }>()

  // Y goes to the selection bar, as to the one of a batch download.
  useEffect(() => {
    setSelecting(picked.size > 0)
    return () => setSelecting(false)
  }, [picked.size])

  async function scan() {
    setScanning(true)
    setError('')
    try {
      const next = await api.doctorScan()
      setReport(next)
      // Only what is still listed stays picked.
      const listed = new Set([...next.broken, ...next.duplicates.flatMap((g) => g.copies)].map((s) => s.path))
      setPicked((old) => new Set([...old].filter((path) => listed.has(path))))
    } catch (e) {
      setError(errorText(e))
    } finally {
      setScanning(false)
    }
  }

  function pick(paths: string[], on: boolean) {
    setOutcome(undefined)
    setPicked((old) => {
      const next = new Set(old)
      for (const path of paths) {
        if (on) next.add(path)
        else next.delete(path)
      }
      return next
    })
  }

  function chooseTab(next: DoctorTab) {
    setTab(next)
    setPicked(new Set())
    setOutcome(undefined)
  }

  // Read each time, as Settings may have changed it. Unknown: the stronger warning.
  async function askDelete(paths: string[]) {
    if (!paths.length) return
    const mode = await api.deleteMode().then((d) => d.mode, () => 'permanent' as const)
    setDoomed({ paths, mode })
  }

  async function remove() {
    if (!doomed || busy) return
    const { paths, mode } = doomed
    const results: Removal[] = []
    let refused = ''
    setBusy(true)
    setError('')
    setOutcome(undefined)
    stop() // a playing song would be in the way
    try {
      for (let i = 0; i < paths.length; i += PER_REQUEST) {
        results.push(...(await api.doctorDelete(paths.slice(i, i + PER_REQUEST), mode)).results)
      }
    } catch (e) {
      refused = errorText(e)
    }
    const failed = results.filter((r) => r.status === 'failed')
    const deleted = results.length - failed.length
    pick(results.filter((r) => r.status === 'deleted').map((r) => r.path), false)
    // After pick, which clears the message of the last time.
    if (results.length) setOutcome({ mode, deleted, failed })
    setDoomed(undefined)
    setBusy(false)
    await scan()
    // After the scan, which clears the error.
    if (refused) setError(refused)
  }

  return {
    report, tab, chooseTab, scan, scanning, busy, error, dismissError: () => setError(''),
    // Worded on each render, so that it follows a language change.
    notice: outcome ? describe(outcome) : '',
    picked, pick, clear: () => setPicked(new Set()), doomed, askDelete, cancelDelete: () => setDoomed(undefined), remove,
  }
}

export type Doctor = ReturnType<typeof useDoctor>
