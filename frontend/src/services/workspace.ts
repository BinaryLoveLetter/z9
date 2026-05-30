import { fetchWithAuth } from './auth'
import { withTraceHeader } from '../utils/trace'
import { t } from '../i18n'

export interface WorkspaceSaveResponse {
  ok?: boolean
  path?: string
  hash?: string
  size?: number
  message?: string
  error?: string
}

export class WorkspaceSaveConflictError extends Error {
  currentHash?: string

  constructor(message: string, currentHash?: string) {
    super(message)
    this.name = 'WorkspaceSaveConflictError'
    this.currentHash = currentHash
  }
}

async function readWorkspaceSaveResponse(res: Response): Promise<WorkspaceSaveResponse> {
  const contentType = res.headers.get('content-type')
  if (!contentType?.includes('application/json')) {
    const text = await res.text()
    return { error: text || `HTTP ${res.status}` }
  }
  return await res.json().catch(() => ({ error: `HTTP ${res.status}` }))
}

export async function saveWorkspaceFile(path: string, content: string, baseHash?: string): Promise<WorkspaceSaveResponse> {
  const res = await fetchWithAuth('/api/workspace/save', {
    method: 'POST',
    headers: withTraceHeader({ 'Content-Type': 'application/json' }),
    body: JSON.stringify({ path, content, base_hash: baseHash || '' }),
  })
  const data = await readWorkspaceSaveResponse(res)
  if (res.status === 409) {
    throw new WorkspaceSaveConflictError(data.error || t('workspace.saveConflict'), data.hash)
  }
  if (!res.ok || data.ok === false) {
    throw new Error(data.error || t('workspace.saveFailedStatus', { status: res.status }))
  }
  return data
}
