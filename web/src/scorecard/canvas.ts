// Small drawing helpers for the card.

const FAMILY = '"Segoe UI Variable Display", "Segoe UI", system-ui, -apple-system, Roboto, sans-serif'

export const font = (size: number, weight = 400) => `${weight} ${size}px ${FAMILY}`

export function roundedPath(ctx: CanvasRenderingContext2D, x: number, y: number, w: number, h: number, r: number) {
  ctx.beginPath()
  ctx.moveTo(x + r, y)
  ctx.arcTo(x + w, y, x + w, y + h, r)
  ctx.arcTo(x + w, y + h, x, y + h, r)
  ctx.arcTo(x, y + h, x, y, r)
  ctx.arcTo(x, y, x + w, y, r)
  ctx.closePath()
}

/** text cut with an ellipsis to fit width, in the current font. */
export function clip(ctx: CanvasRenderingContext2D, text: string, width: number) {
  if (ctx.measureText(text).width <= width) return text
  const chars = [...text]
  while (chars.length && ctx.measureText(`${chars.join('')}…`).width > width) chars.pop()
  return `${chars.join('').trimEnd()}…`
}

/** Sets the font at size, smaller if text does not fit width, and returns it, cut if it still does not. */
export function fit(ctx: CanvasRenderingContext2D, text: string, width: number, size: number, weight: number) {
  ctx.font = font(size, weight)
  const wide = ctx.measureText(text).width
  if (wide > width) ctx.font = font(Math.max(Math.floor((size * width) / wide), Math.round(size * 0.65)), weight)
  return clip(ctx, text, width)
}

/** text on at most max lines. A word wider than a line, as in Japanese, breaks anywhere. */
export function wrap(ctx: CanvasRenderingContext2D, text: string, width: number, max: number) {
  const lines: string[] = []
  let line = ''
  for (const word of text.split(/(\s+)/)) {
    if (ctx.measureText(line + word).width <= width) {
      line += word
      continue
    }
    if (line.trim()) lines.push(line.trim())
    line = ''
    for (const char of word.trimStart()) {
      if (ctx.measureText(line + char).width > width && line) {
        lines.push(line)
        line = ''
      }
      line += char
    }
  }
  if (line.trim()) lines.push(line.trim())
  if (lines.length <= max) return lines
  return [...lines.slice(0, max - 1), clip(ctx, lines.slice(max - 1).join(' '), width)]
}

export function star(ctx: CanvasRenderingContext2D, x: number, y: number, radius: number) {
  ctx.beginPath()
  for (let i = 0; i < 10; i++) {
    const angle = (Math.PI / 5) * i - Math.PI / 2
    const r = i % 2 ? radius * 0.45 : radius
    ctx.lineTo(x + r * Math.cos(angle), y + r * Math.sin(angle))
  }
  ctx.closePath()
}

/** Draws image to fill the box, cropping what does not fit. */
export function cover(ctx: CanvasRenderingContext2D, image: CanvasImageSource & { width: number; height: number }, x: number, y: number, w: number, h: number) {
  const scale = Math.max(w / image.width, h / image.height)
  const sw = w / scale
  const sh = h / scale
  ctx.drawImage(image, (image.width - sw) / 2, (image.height - sh) / 2, sw, sh, x, y, w, h)
}
