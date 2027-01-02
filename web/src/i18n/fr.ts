import type { Dictionary } from './en'
import common from './fr/common'
import credits from './fr/credits'
import doctor from './fr/doctor'
import launcher from './fr/launcher'
import library from './fr/library'
import maintenance from './fr/maintenance'
import manage from './fr/manage'
import scores from './fr/scores'
import setlists from './fr/setlists'
import setup from './fr/setup'
import shell from './fr/shell'
import sources from './fr/sources'
import transfer from './fr/transfer'
import visuals from './fr/visuals'

const fr: Dictionary = { ...common, ...shell, ...library, ...manage, ...setup, ...maintenance, ...transfer, ...sources, ...doctor, ...scores, ...setlists, ...launcher, ...credits, ...visuals }
export default fr
