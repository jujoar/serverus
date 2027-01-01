import type { Dictionary } from './en'
import common from './pt/common'
import doctor from './pt/doctor'
import library from './pt/library'
import maintenance from './pt/maintenance'
import manage from './pt/manage'
import scores from './pt/scores'
import setup from './pt/setup'
import shell from './pt/shell'
import sources from './pt/sources'
import transfer from './pt/transfer'

const pt: Dictionary = { ...common, ...shell, ...library, ...manage, ...setup, ...maintenance, ...transfer, ...sources, ...doctor, ...scores }
export default pt
