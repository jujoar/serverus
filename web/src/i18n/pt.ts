import type { Dictionary } from './en'
import common from './pt/common'
import library from './pt/library'
import maintenance from './pt/maintenance'
import manage from './pt/manage'
import setup from './pt/setup'
import shell from './pt/shell'

const pt: Dictionary = { ...common, ...shell, ...library, ...manage, ...setup, ...maintenance }
export default pt
