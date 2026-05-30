export interface Session {
  id: string
  title: string
  modelId: string
  messageCount: number
  createdAt: string
  updatedAt: string
}

export interface SessionResponse {
  id?: string
  title?: string
  model_id?: string
  message_count?: number
  created_at?: string
  updated_at?: string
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
    messageCount: Number(response.message_count || 0),
    createdAt: String(response.created_at || ''),
    updatedAt: String(response.updated_at || ''),
  }
}
