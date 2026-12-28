import { useState } from 'react'
import { useNodeSetup } from './useNodeSetup'

export type SetupChoice = 'create' | 'join'

/** What setup saved; from then on it cannot run again. */
export interface SetupResult {
  joinCode?: string // a network was created
  peerReached?: boolean // a network was joined
}

/** Every field of the setup wizard, kept here so that Back loses nothing. */
export function useSetupForm() {
  const node = useNodeSetup()
  const [choice, setChoice] = useState<SetupChoice>('create')
  const [typedNetworkName, setNetworkName] = useState<string>() // undefined: untouched
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [joinCode, setJoinCode] = useState('')
  const [address, setAddress] = useState('')
  const [adminRequired, setAdminRequired] = useState(false) // no peer sent an admin
  const [result, setResult] = useState<SetupResult>()
  const networkName = typedNetworkName ?? node.defaults?.suggested_network_name ?? ''

  return {
    node, choice, setChoice, networkName, setNetworkName, username, setUsername, password, setPassword,
    joinCode, setJoinCode, address, setAddress, adminRequired, setAdminRequired, result, setResult,
  }
}

export type SetupForm = ReturnType<typeof useSetupForm>
