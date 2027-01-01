import type { Song, SongScore } from '../../api'
import ErrorBanner from '../../components/ErrorBanner'
import ModalHeader from '../../components/ModalHeader'
import { useCardImage } from '../../hooks/useCardImage'
import { useModal } from '../../hooks/useModal'
import { useScoreCard } from '../../hooks/useScoreCard'
import { t } from '../../i18n'
import CardOptions from './CardOptions'
import CardPreview from './CardPreview'
import ExportButtons from './ExportButtons'
import ScorePicker from './ScorePicker'

/** Makes a shareable picture of a score on a song. */
export default function ScoreCardStudio({ song, score, players, onClose }: { song: Song; score?: SongScore; players?: SongScore[]; onClose: () => void }) {
  const ref = useModal()
  const card = useScoreCard(song, score, players)
  const { canvas, file } = useCardImage(card.data, card.art, card.prefs.aspect, card.prefs.style)

  return (
    <dialog ref={ref} aria-modal="true" onClose={onClose} aria-labelledby="scorecard-title" className="modal scorecard-modal">
      <div className="flex flex-col gap-3">
        <ModalHeader id="scorecard-title" title={t('scorecard.title')} onClose={() => ref.current?.close()} />
        <p className="-mt-2 break-words text-muted">{song.title} · {song.artist}</p>
        <ErrorBanner message={card.error} />
        <div className="grid min-w-0 grid-cols-1 gap-4 md:grid-cols-2">
          <div className="min-w-0 md:sticky md:top-0 md:self-start">
            <CardPreview canvas={canvas} data={card.data} aspect={card.prefs.aspect} ready={!!file} />
          </div>
          <div className="flex min-w-0 flex-col gap-4">
            <ExportButtons file={file} />
            <ScorePicker card={card} />
            <CardOptions card={card} />
          </div>
        </div>
      </div>
    </dialog>
  )
}
