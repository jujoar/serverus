import type { ComponentType } from 'react'
import { api, ApiError } from '../../api'
import type { SetupChoice, SetupForm, SetupResult } from '../../hooks/useSetupForm'
import AdminStep from './AdminStep'
import ConnectStep from './ConnectStep'
import FolderStep from './FolderStep'
import JoinCodeStep from './JoinCodeStep'
import NetworkStep from './NetworkStep'

export interface SetupStep {
  id: string
  title: string
  Body: ComponentType<{ form: SetupForm }>
  validate?: (form: SetupForm) => string // empty: the user may advance
  submit?: (form: SetupForm) => Promise<SetupResult> // saves the setup
  action?: string // label of the button instead of Next
  rejects?: RegExp // server errors that are fixed in this step
}

const validAdmin = (form: SetupForm) => {
  if (!form.username.trim()) return 'Enter an admin username.'
  return form.password.length < 8 ? 'The password needs at least 8 characters.' : ''
}

const network: SetupStep = {
  id: 'network',
  title: 'Network & Node',
  Body: NetworkStep,
  rejects: /node_name|network_name|sync_mode|join code|address must|too many peers/,
  validate: (form) => {
    if (form.choice === 'create') return form.networkName.trim() ? '' : 'Enter a network name.'
    return form.joinCode.trim().startsWith('svrs1_') ? '' : 'Paste the Join Code; it starts with svrs1_.'
  },
}

const folder: SetupStep = {
  id: 'folder',
  title: 'Clone Hero Folder',
  Body: FolderStep,
  rejects: /songs_dir/,
  validate: (form) =>
    /^([a-z]:[\\/]|\\\\|\/)/i.test(form.node.songsDir.trim()) ? '' : 'Enter the full path of your songs folder.',
}

const admin: SetupStep = {
  id: 'admin',
  title: 'Admin Account',
  Body: AdminStep,
  action: 'Create Network',
  validate: validAdmin,
  submit: async (form) => {
    const { join_code } = await api.createNetwork({
      ...form.node.body(), network_name: form.networkName.trim(),
      admin_username: form.username.trim(), admin_password: form.password,
    })
    return { joinCode: join_code }
  },
}

const joinCode: SetupStep = { id: 'join-code', title: 'Your Join Code', Body: JoinCodeStep }

const connect: SetupStep = {
  id: 'connect',
  title: 'Connect & Admin',
  Body: ConnectStep,
  action: 'Join Network',
  validate: (form) => (form.adminRequired || form.username || form.password ? validAdmin(form) : ''),
  submit: async (form) => {
    const address = form.address.trim()
    try {
      const result = await api.joinNetwork({
        ...form.node.body(), join_code: form.joinCode.trim(), peers: address ? [address] : [],
        admin_username: form.username.trim(), admin_password: form.password,
      })
      return { peerReached: result.peer_reached }
    } catch (e) {
      if (e instanceof ApiError && e.status === 422) form.setAdminRequired(true)
      throw e
    }
  },
}

/** The wizard is these lists, in order: add a step here. */
export const SETUP_STEPS: Record<SetupChoice, SetupStep[]> = {
  create: [network, folder, admin, joinCode],
  join: [network, folder, connect],
}
