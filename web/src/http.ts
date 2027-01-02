// The requests behind api.ts: JSON calls, uploads and their errors.
import { t, tValue, type Key } from './i18n'

// Used only when the backend sends no error message of its own.
const EXPLANATIONS: Record<number, Key> = {
  401: 'error.401',
  403: 'error.403',
  404: 'error.404',
  409: 'error.409',
  429: 'error.429',
  500: 'error.500',
  502: 'error.unreachable',
  503: 'error.unreachable',
  504: 'error.unreachable',
}

export class ApiError extends Error {
  status: number // 0 if there was no response
  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

export const errorText = (e: unknown) => (e instanceof Error ? e.message : String(e))

/** What an error code of the backend means; undefined for an unknown one. */
export function codeText(code: string) {
  const text = tValue('code', code)
  return text === code ? undefined : text
}

let onUnauthorized = () => {}
/** Called when a request other than login or me finds the session gone. */
export const setUnauthorizedHandler = (fn: () => void) => {
  onUnauthorized = fn
}

export async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  let res: Response
  try {
    res = await fetch(path, {
      method,
      credentials: 'include',
      headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    })
  } catch {
    throw new ApiError(0, t('error.unreachable'))
  }
  return answer<T>(res.status, await res.json().catch(() => null), path)
}

/** The body of a response, or the error it stands for. */
function answer<T>(status: number, data: any, path: string): T {
  if (status < 200 || status > 299) {
    if (status === 401 && !path.startsWith('/api/auth/')) onUnauthorized()
    const known = EXPLANATIONS[status]
    // A code has its own words in every language; other server text is English.
    const coded = data?.code ? codeText(data.code) : undefined
    const message = coded || data?.error || (known ? t(known) : t('error.http', { status }))
    throw new ApiError(status, message)
  }
  if (data === null) throw new ApiError(status, t('error.invalidResponse'))
  return data as T
}

/**
 * Posts a multipart form, which the browser streams from disk. share is the part
 * sent so far, 0 to 1.
 */
export function upload<T>(path: string, form: FormData, onProgress: (share: number) => void, signal: AbortSignal) {
  return new Promise<T>((resolve, reject) => {
    // XMLHttpRequest, as fetch does not tell how much of an upload has gone.
    const request = new XMLHttpRequest()
    request.open('POST', path)
    request.withCredentials = true
    request.responseType = 'json'
    request.setRequestHeader('X-Serverus-Upload', '1')
    request.upload.onprogress = (e) => e.lengthComputable && onProgress(e.loaded / e.total)
    request.upload.onload = () => onProgress(1)
    request.onload = () => {
      try {
        resolve(answer<T>(request.status, request.response, path))
      } catch (e) {
        reject(e)
      }
    }
    request.onerror = request.onabort = () => reject(new ApiError(0, t('error.unreachable')))
    signal.addEventListener('abort', () => request.abort())
    request.send(form)
  })
}
