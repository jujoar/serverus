import type { Dictionary } from './en'
import catalog from './es/catalog'
import common from './es/common'
import credits from './es/credits'
import doctor from './es/doctor'
import launcher from './es/launcher'
import library from './es/library'
import maintenance from './es/maintenance'
import manage from './es/manage'
import scores from './es/scores'
import setlists from './es/setlists'
import setup from './es/setup'
import shell from './es/shell'
import sources from './es/sources'
import transfer from './es/transfer'
import visuals from './es/visuals'

const es: Dictionary = { ...common, ...shell, ...library, ...manage, ...setup, ...maintenance, ...transfer, ...sources, ...doctor, ...scores, ...setlists, ...launcher, ...credits, ...visuals, ...catalog }
export default es
