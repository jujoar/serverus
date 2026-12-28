import { useCallback, useEffect, useState } from 'react'
import { api, errorText, type AccessUrls } from '../api'

/** The addresses other devices can open this node at. */
export function useAccessUrls() {
  const [data, setData] = useState<AccessUrls>()
  const [error, setError] = useState('')

  const refresh = useCallback(() => {
    setError('')
    api.accessUrls().then(setData, (e) => setError(errorText(e)))
  }, [])
  useEffect(refresh, [refresh])

  return { data, error, refresh }
}
