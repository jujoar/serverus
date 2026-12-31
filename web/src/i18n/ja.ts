import type { Dictionary } from './en'
import common from './ja/common'
import library from './ja/library'
import maintenance from './ja/maintenance'
import manage from './ja/manage'
import setup from './ja/setup'
import shell from './ja/shell'

const ja: Dictionary = { ...common, ...shell, ...library, ...manage, ...setup, ...maintenance }
export default ja
