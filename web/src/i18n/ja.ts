import type { Dictionary } from './en'
import common from './ja/common'
import doctor from './ja/doctor'
import launcher from './ja/launcher'
import library from './ja/library'
import maintenance from './ja/maintenance'
import manage from './ja/manage'
import scores from './ja/scores'
import setlists from './ja/setlists'
import setup from './ja/setup'
import shell from './ja/shell'
import sources from './ja/sources'
import transfer from './ja/transfer'

const ja: Dictionary = { ...common, ...shell, ...library, ...manage, ...setup, ...maintenance, ...transfer, ...sources, ...doctor, ...scores, ...setlists, ...launcher }
export default ja
