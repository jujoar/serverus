import DownchartSetting from '../../components/DownchartSetting'
import { arrowKeys } from '../../hooks/arrowKeys'

export default function Difficulties() {
  return (
    <div className="card flex flex-col gap-3">
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="eyebrow mr-auto">Missing difficulties</h3>
        <span className="badge">This device</span>
      </div>
      <p className="text-sm text-muted">Whether to generate them for the downloads you queue from here.</p>
      <div onKeyDown={arrowKeys}>
        <DownchartSetting />
      </div>
    </div>
  )
}
