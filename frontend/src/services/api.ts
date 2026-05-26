import { fetchWithAuth } from './auth'
import { t } from '../i18n'
import { withTraceHeader } from '../utils/trace'

const API_BASE = '/api'

async function request<T = unknown>(method: string, path: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = withTraceHeader({ 'Content-Type': 'application/json' })
  const res = await fetchWithAuth(`${API_BASE}${path}`, { method, headers, body: body ? JSON.stringify(body) : undefined })
  if (!res.ok) {
    const text = await res.text()
    const msg = res.status === 0 ? t('api.cannotConnect') :
      res.status === 401 ? t('api.unauthorized') : res.status === 404 ? t('api.notFound') :
      res.status >= 500 ? t('api.serverError') : template(t('api.requestFailedWithStatus'), { status: String(res.status) })
    try { document.dispatchEvent(new CustomEvent("alaric-toast", { detail: msg })) } catch { /* ignore */ }
    throw new Error(text || `HTTP ${res.status}`)
  }
  const contentType = res.headers.get('content-type')
  if (contentType?.includes('application/json')) {
    const data = await res.json()
    // Check for application-level error: {ok: false, error: "..."}
    if (data && typeof data === 'object' && data.ok === false) {
      const errMsg = (data as Record<string, unknown>).error as string || t('api.requestFailed')
      try { document.dispatchEvent(new CustomEvent("alaric-toast", { detail: errMsg })) } catch { /* */ }
      throw new Error(errMsg)
    }
    return data as T
  }
  return { content: await res.text() } as T
}

export const api = {
  get: <T = unknown>(path: string) => request<T>('GET', path),
  post: <T = unknown>(path: string, body?: unknown) => request<T>('POST', path, body),
  delete: <T = unknown>(path: string) => request<T>('DELETE', path),
  put: <T = unknown>(path: string, body?: unknown) => request<T>('PUT', path, body),
  postForm: async (path: string, body: Record<string, string>) => {
    const fd = new FormData()
    Object.entries(body).forEach(([k, v]) => fd.append(k, v))
    const res = await fetchWithAuth(`${API_BASE}${path}`, { method: 'POST', headers: withTraceHeader(), body: fd })
    if (!res.ok) {
      const text = await res.text()
      const msg = res.status >= 500 ? t('api.serviceError') : template(t('api.requestFailedWithStatus'), { status: String(res.status) })
      try { document.dispatchEvent(new CustomEvent('alaric-toast', { detail: msg })) } catch { /* ignore */ }
      throw new Error(text || `HTTP ${res.status}`)
    }
    const contentType = res.headers.get('content-type')
    if (!contentType?.includes('application/json')) return { content: await res.text() }
    const data = await res.json()
    if (data && typeof data === 'object' && data.ok === false) {
      const errMsg = (data as Record<string, unknown>).error as string || t('api.requestFailed')
      try { document.dispatchEvent(new CustomEvent('alaric-toast', { detail: errMsg })) } catch { /* ignore */ }
      throw new Error(errMsg)
    }
    return data
  },
}

function template(value: string, replacements: Record<string, string>) {
  return Object.entries(replacements).reduce((text, [key, replacement]) => text.replace(`{${key}}`, replacement), value)
}
