import { setDownchartPreference, useDownchartPreference } from '../hooks/useDownchart'
import { t } from '../i18n'
import Segmented from './Segmented'

const OPTIONS = ['ask', 'always', 'off'] as const

/** The downcharter preference; every instance shows the same value. */
export default function DownchartSetting() {
  const preference = useDownchartPreference()
  const options = OPTIONS.map((id) => [id, t(`downchart.${id}`)] as const)
  return <Segmented label={t('downchart.preference')} options={options} value={preference} onChange={setDownchartPreference} />
}
