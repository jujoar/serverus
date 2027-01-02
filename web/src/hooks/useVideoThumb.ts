// A still from each video, taken one video at a time: a browser opens only six
// connections to a server, and a handheld cannot decode thirty videos at once.
import { useEffect, useState, type RefObject } from 'react'

const stills = new Map<string, string>() // by url, which changes with the file
let chain: Promise<unknown> = Promise.resolve()
const WIDTH = 320
const TIMEOUT = 8000

function capture(url: string) {
  return new Promise<string>((resolve) => {
    const video = document.createElement('video')
    const done = (still: string) => {
      window.clearTimeout(timer)
      video.removeAttribute('src')
      video.load() // lets go of the connection
      resolve(still)
    }
    const timer = window.setTimeout(() => done(''), TIMEOUT)
    video.muted = true
    video.preload = 'auto'
    video.onerror = () => done('')
    // A moment in, as many videos begin on black.
    video.onloadedmetadata = () => (video.currentTime = Math.min(1, (video.duration || 2) / 2))
    video.onseeked = () => {
      const canvas = document.createElement('canvas')
      canvas.width = WIDTH
      canvas.height = Math.round((WIDTH * video.videoHeight) / (video.videoWidth || WIDTH))
      canvas.getContext('2d')?.drawImage(video, 0, 0, canvas.width, canvas.height)
      done(canvas.height ? canvas.toDataURL('image/jpeg', 0.7) : '')
    }
    video.src = url
  })
}

/** The still of the video in view at ref: '' if it has none this browser shows. */
export function useVideoThumb(url: string, ref: RefObject<Element | null>) {
  const [still, setStill] = useState(() => stills.get(url))

  useEffect(() => {
    setStill(stills.get(url))
    if (stills.has(url)) return
    let gone = false
    const observer = new IntersectionObserver(([entry]) => {
      if (!entry.isIntersecting) return
      observer.disconnect()
      chain = chain.then(async () => {
        if (gone) return
        const taken = await capture(url)
        stills.set(url, taken)
        if (!gone) setStill(taken)
      })
    })
    observer.observe(ref.current!)
    return () => {
      gone = true
      observer.disconnect()
    }
  }, [url, ref])

  return still
}
