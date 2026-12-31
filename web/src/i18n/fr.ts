import type { Dictionary } from './en'
import common from './fr/common'
import library from './fr/library'
import maintenance from './fr/maintenance'
import manage from './fr/manage'
import setup from './fr/setup'
import shell from './fr/shell'
import transfer from './fr/transfer'

const fr: Dictionary = { ...common, ...shell, ...library, ...manage, ...setup, ...maintenance, ...transfer }
export default fr
