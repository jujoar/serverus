import type { Dictionary } from './en'
import common from './fr/common'
import library from './fr/library'
import maintenance from './fr/maintenance'
import manage from './fr/manage'
import setup from './fr/setup'
import shell from './fr/shell'

const fr: Dictionary = { ...common, ...shell, ...library, ...manage, ...setup, ...maintenance }
export default fr
