// The base dictionary: its keys are the only valid translation keys. A plural
// has a second "_one" key, used when {count} is singular in the active language.
import catalog from './en/catalog'
import common from './en/common'
import credits from './en/credits'
import doctor from './en/doctor'
import launcher from './en/launcher'
import library from './en/library'
import maintenance from './en/maintenance'
import manage from './en/manage'
import scores from './en/scores'
import setlists from './en/setlists'
import setup from './en/setup'
import shell from './en/shell'
import sources from './en/sources'
import transfer from './en/transfer'
import visuals from './en/visuals'

const en = { ...common, ...shell, ...library, ...manage, ...setup, ...maintenance, ...transfer, ...sources, ...doctor, ...scores, ...setlists, ...launcher, ...credits, ...visuals, ...catalog }

export type Key = keyof typeof en
export type Dictionary = Record<Key, string>
export default en
