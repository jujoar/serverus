// Handing the drawn PNG to the device.

/** The clipboard takes images only on localhost and HTTPS. */
export const canCopy = () => window.isSecureContext && !!navigator.clipboard?.write && typeof ClipboardItem !== 'undefined'

export function canShare() {
  try {
    return !!navigator.canShare?.({ files: [new File(['.'], 'card.png', { type: 'image/png' })] })
  } catch {
    return false
  }
}

export function download(file: File) {
  const link = document.createElement('a')
  link.href = URL.createObjectURL(file)
  link.download = file.name
  link.click()
  // Later, as the browser may still be reading it.
  window.setTimeout(() => URL.revokeObjectURL(link.href), 30_000)
}

export const copy = (file: File) => navigator.clipboard.write([new ClipboardItem({ 'image/png': file })])

export const share = (file: File) => navigator.share({ files: [file] })
