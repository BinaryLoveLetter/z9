export interface Session {
  id: string
  title: string
  modelId: string
  workingDir: string
  pinned: boolean
  archived: boolean
  messageCount: number
  lastOpenedAt: string
  createdAt: string
  updatedAt: string
}

export interface SessionResponse {
  id?: string
  title?: string
  model_id?: string
  working_dir?: string
  pinned?: boolean | number
  archived?: boolean | number
  message_count?: number
  count?: number
  last_opened_at?: string | number
  created_at?: string
  updated_at?: string
}

export interface SessionPageResponse {
  sessions?: SessionResponse[]
  current_session?: SessionResponse
  limit?: number
  offset?: number
  has_more?: boolean
  working_dir?: string
}

export interface RecommendedSessionResponse {
  id: string
  title: string
  count?: number
  message_count: number
  score?: number
  reason?: string
}

export function toSession(response: SessionResponse): Session {
  return {
    id: String(response.id || ''),
    title: String(response.title || 'Untitled'),
    modelId: String(response.model_id || ''),
    workingDir: String(response.working_dir || ''),
    pinned: asBoolean(response.pinned),
    archived: asBoolean(response.archived),
    messageCount: Number(response.message_count ?? response.count ?? 0),
    lastOpenedAt: normalizeSessionDate(response.last_opened_at),
    createdAt: normalizeSessionDate(response.created_at),
    updatedAt: normalizeSessionDate(response.updated_at),
  }
}

function asBoolean(value: unknown): boolean {
  return value === true || value === 1 || value === '1' || value === 'true'
}

function normalizeSessionDate(value: unknown): string {
  if (value === undefined || value === null || value === '') return ''
  const numeric = typeof value === 'number' ? value : typeof value === 'string' && /^\d+$/.test(value) ? Number(value) : NaN
  if (Number.isFinite(numeric)) {
    const ms = numeric < 1000000000000 ? numeric * 1000 : numeric
    return new Date(ms).toISOString()
  }
  const date = new Date(String(value))
  if (Number.isNaN(date.getTime())) return String(value)
  return date.toISOString()
}
