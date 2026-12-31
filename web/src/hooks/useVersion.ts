import { useEffect, useState } from 'react'
import { api } from '../api'

/** The version the node runs; undefined until known. */
export function useVersion() {
  const [version, setVersion] = useState<string>()

  useEffect(() => {
    api.version().then((v) => setVersion(v.version), () => {})
  }, [])

  return version
}
