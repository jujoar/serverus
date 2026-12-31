import type { Dictionary } from './en'
import common from './es/common'
import library from './es/library'
import maintenance from './es/maintenance'
import manage from './es/manage'
import setup from './es/setup'
import shell from './es/shell'

const es: Dictionary = { ...common, ...shell, ...library, ...manage, ...setup, ...maintenance }
export default es
