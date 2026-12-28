import { setDownchartPreference, useDownchartPreference } from '../hooks/useDownchart'
import Segmented from './Segmented'

const OPTIONS = [['ask', 'Ask'], ['always', 'Always'], ['off', 'Off']] as const

/** The downcharter preference; every instance shows the same value. */
export default function DownchartSetting() {
  const preference = useDownchartPreference()
  return <Segmented label="Generate missing difficulties" options={OPTIONS} value={preference} onChange={setDownchartPreference} />
}
