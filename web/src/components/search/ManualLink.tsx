import { t } from '../../i18n'
import CopyButton from '../CopyButton'

/** Copies the address of the page where a chart that Serverus cannot download is fetched by hand. */
export default function ManualLink({ url, title, className }: { url: string; title: string; className?: string }) {
  return <CopyButton text={url} label="link.copy" name={t('link.copyPageNamed', { title })} className={className} address />
}
