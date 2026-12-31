import type { Dictionary } from './en'
import common from './es/common'
import library from './es/library'
import maintenance from './es/maintenance'
import manage from './es/manage'
import setup from './es/setup'
import shell from './es/shell'
import sources from './es/sources'
import transfer from './es/transfer'

const es: Dictionary = { ...common, ...shell, ...library, ...manage, ...setup, ...maintenance, ...transfer, ...sources }
export default es
