import type { Dictionary } from './en'
import common from './fr/common'
import doctor from './fr/doctor'
import library from './fr/library'
import maintenance from './fr/maintenance'
import manage from './fr/manage'
import setup from './fr/setup'
import shell from './fr/shell'
import sources from './fr/sources'
import transfer from './fr/transfer'

const fr: Dictionary = { ...common, ...shell, ...library, ...manage, ...setup, ...maintenance, ...transfer, ...sources, ...doctor }
export default fr
