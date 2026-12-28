import api from './api'

export interface DownloadResult {
  ok: boolean
  message?: string
  errors?: number
  filename?: string
}

// Axios headers come as an AxiosHeaders instance; a plain object is accepted
// too so the helpers work in tests and with any future axios shape.
type HeaderBag = {
  get?: (name: string) => unknown
  [key: string]: unknown
}

function headerValue(headers: unknown, name: string): string {
  if (!headers || typeof headers !== 'object') return ''
  const bag = headers as HeaderBag
  const value = typeof bag.get === 'function'
    ? bag.get(name)
    : (bag[name] ?? bag[name.toLowerCase()])
  if (value == null) return ''
  if (Array.isArray(value)) return value.map(String).join(', ')
  return typeof value === 'string' ? value : String(value)
}

// filenameFromDisposition reads the name a download response asks for,
// including the RFC 5987 form a unicode name may arrive in.
export function filenameFromDisposition(disposition: string, fallback: string): string {
  if (!disposition) return fallback
  const extended = /filename\*\s*=\s*([^;]+)/i.exec(disposition)
  if (extended) {
    let value = extended[1].trim().replace(/^["']|["']$/g, '')
    const utf8 = /^UTF-8''/i.exec(value)
    if (utf8) value = value.slice(utf8[0].length)
    try {
      return decodeURIComponent(value) || fallback
    } catch {
      return value || fallback
    }
  }
  const quoted = /filename\s*=\s*"([^"]*)"/i.exec(disposition)
  if (quoted && quoted[1]) return quoted[1]
  const plain = /filename\s*=\s*([^;\s]+)/i.exec(disposition)
  if (plain && plain[1]) return plain[1].replace(/^"|"$/g, '')
  return fallback
}

function panelMessage(text: string): string {
  if (!text) return ''
  try {
    const parsed = JSON.parse(text) as { msg?: unknown, message?: unknown }
    if (typeof parsed.msg === 'string' && parsed.msg) return parsed.msg
    if (typeof parsed.message === 'string' && parsed.message) return parsed.message
  } catch {
    // Not a panel answer; keep the text itself.
  }
  return text.length > 300 ? text.slice(0, 300) : text
}

async function errorText(data: unknown): Promise<string> {
  if (data == null) return ''
  if (typeof data === 'string') return panelMessage(data)
  if (typeof Blob !== 'undefined' && data instanceof Blob) {
    let text: string
    try {
      text = await data.text()
    } catch {
      return ''
    }
    return panelMessage(text)
  }
  if (typeof data === 'object') {
    const obj = data as { msg?: unknown, message?: unknown }
    if (typeof obj.msg === 'string') return obj.msg
    if (typeof obj.message === 'string') return obj.message
  }
  return ''
}

// saveBlob hands a downloaded body to the browser as a file.
export function saveBlob(blob: Blob, filename: string): void {
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  link.style.display = 'none'
  document.body.appendChild(link)
  link.click()
  link.remove()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}

// downloadFromPanel fetches a binary endpoint through axios so an error the
// server answered with can still become a message instead of replacing the
// page with JSON.
export async function downloadFromPanel(
  url: string,
  params: Record<string, string | number> = {},
  fallbackName = 'backup.db',
): Promise<DownloadResult> {
  try {
    const resp = await api.get<Blob>(url, { params, responseType: 'blob' })
    const contentType = headerValue(resp.headers, 'content-type').toLowerCase()
    if (contentType.includes('application/json')) {
      const message = await errorText(resp.data)
      return { ok: false, message: message || 'download failed' }
    }
    const filename = filenameFromDisposition(headerValue(resp.headers, 'content-disposition'), fallbackName)
    const errors = Number(headerValue(resp.headers, 'x-node-backup-errors') || 0) || 0
    saveBlob(resp.data, filename)
    return { ok: true, errors, filename }
  } catch (e) {
    const err = e as { message?: string, response?: { status?: number, data?: unknown } }
    let message = await errorText(err?.response?.data)
    if (!message && err?.response?.status) message = 'HTTP ' + err.response.status
    if (!message) message = err?.message ?? String(e)
    return { ok: false, message }
  }
}
