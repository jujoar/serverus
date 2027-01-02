import type { Dictionary } from './en'
import catalog from './pt/catalog'
import common from './pt/common'
import credits from './pt/credits'
import doctor from './pt/doctor'
import launcher from './pt/launcher'
import library from './pt/library'
import maintenance from './pt/maintenance'
import manage from './pt/manage'
import scores from './pt/scores'
import setlists from './pt/setlists'
import setup from './pt/setup'
import shell from './pt/shell'
import sources from './pt/sources'
import transfer from './pt/transfer'
import visuals from './pt/visuals'

const pt: Dictionary = { ...common, ...shell, ...library, ...manage, ...setup, ...maintenance, ...transfer, ...sources, ...doctor, ...scores, ...setlists, ...launcher, ...credits, ...visuals, ...catalog }
export default pt
