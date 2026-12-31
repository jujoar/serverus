import type { Dictionary } from './en'
import common from './pt/common'
import library from './pt/library'
import maintenance from './pt/maintenance'
import manage from './pt/manage'
import setup from './pt/setup'
import shell from './pt/shell'
import transfer from './pt/transfer'

const pt: Dictionary = { ...common, ...shell, ...library, ...manage, ...setup, ...maintenance, ...transfer }
export default pt
