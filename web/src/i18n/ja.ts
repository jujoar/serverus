import type { Dictionary } from './en'
import common from './ja/common'
import library from './ja/library'
import maintenance from './ja/maintenance'
import manage from './ja/manage'
import setup from './ja/setup'
import shell from './ja/shell'
import transfer from './ja/transfer'

const ja: Dictionary = { ...common, ...shell, ...library, ...manage, ...setup, ...maintenance, ...transfer }
export default ja
