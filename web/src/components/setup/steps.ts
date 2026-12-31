import type { ComponentType } from 'react'
import { api, ApiError } from '../../api'
import type { SetupForm, SetupResult } from '../../hooks/useSetupForm'
import { t, type Key } from '../../i18n'
import AdminStep from './AdminStep'
import ConnectStep from './ConnectStep'
import FolderStep from './FolderStep'
import JoinCodeStep from './JoinCodeStep'
import NetworkStep from './NetworkStep'
import WaitingStep from './WaitingStep'

export interface StepProps {
  form: SetupForm
  finish: () => Promise<void> // enters the app
  restart: () => void // back to the first step
}

export interface SetupStep {
  id: string
  title: Key
  Body: ComponentType<StepProps>
  validate?: (form: SetupForm) => string // empty: the user may advance
  submit?: (form: SetupForm) => Promise<SetupResult | void> // a result: the setup is saved
  waits?: boolean // the step advances by itself, so it has no Next button
  action?: Key // label of the button instead of Next
  rejects?: RegExp // server errors that are fixed in this step
}

const validAdmin = (form: SetupForm) => {
  if (!form.username.trim()) return t('validate.username')
  return form.password.length < 8 ? t('validate.password') : ''
}

const network: SetupStep = {
  id: 'network',
  title: 'step.network',
  Body: NetworkStep,
  rejects: /node_name|network_name|sync_mode|join code|address must|too many peers|could not reach|that device/,
  validate: (form) => {
    if (form.choice === 'create') return form.networkName.trim() ? '' : t('validate.networkName')
    if (form.joinMethod === 'request') {
      return /^https?:\/\/./i.test(form.address.trim()) ? '' : t('validate.address')
    }
    return form.joinCode.trim().startsWith('svrs1_') ? '' : t('validate.joinCode')
  },
}

const folder: SetupStep = {
  id: 'folder',
  title: 'step.folder',
  Body: FolderStep,
  rejects: /songs_dir/,
  validate: (form) =>
    /^([a-z]:[\\/]|\\\\|\/)/i.test(form.node.songsDir.trim()) ? '' : t('validate.folder'),
}

const admin: SetupStep = {
  id: 'admin',
  title: 'step.admin',
  Body: AdminStep,
  action: 'setup.create',
  validate: validAdmin,
  submit: async (form) => {
    const { join_code } = await api.createNetwork({
      ...form.node.body(), network_name: form.networkName.trim(),
      admin_username: form.username.trim(), admin_password: form.password,
    })
    return { joinCode: join_code }
  },
}

const joinCode: SetupStep = { id: 'join-code', title: 'step.joinCode', Body: JoinCodeStep }

const connect: SetupStep = {
  id: 'connect',
  title: 'step.connect',
  Body: ConnectStep,
  action: 'setup.join',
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

const requestFolder: SetupStep = {
  ...folder,
  action: 'setup.sendRequest',
  submit: async (form) => {
    const body = { ...form.node.body(), peer_url: form.address.trim() }
    form.setPending(await api.requestJoin(body))
  },
}

const waiting: SetupStep = { id: 'waiting', title: 'step.waiting', Body: WaitingStep, waits: true }

/** The wizard is these lists, in order: add a step here. */
const STEPS = {
  create: [network, folder, admin, joinCode],
  request: [network, requestFolder, waiting],
  code: [network, folder, connect],
}

export const setupSteps = (form: SetupForm): SetupStep[] =>
  STEPS[form.choice === 'create' ? 'create' : form.joinMethod]
