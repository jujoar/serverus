import { useEffect, useState } from 'react'
import { api, errorText, type LaunchMode, type LaunchSetting } from '../api'

export function useLaunchMode() {
  const [setting, setSetting] = useState<LaunchSetting>()
  const [error, setError] = useState('')
  const [saved, setSaved] = useState(false)

  useEffect(() => {
    api.launchMode().then(setSetting, (e) => setError(errorText(e)))
  }, [])

  async function choose(mode: LaunchMode) {
    setError('')
    setSaved(false)
    try {
      setSetting(await api.setLaunchMode(mode))
      setSaved(true)
    } catch (e) {
      setError(errorText(e))
    }
  }

  return { setting, choose, error, saved }
}
