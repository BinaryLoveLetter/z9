import type { Session } from '../store/sessionStore'

export interface SessionResponse {
  id?: string
  title?: string
  message_count?: number
  created_at?: string
  updated_at?: string
}

export interface RecommendedSessionResponse {
  id: string
  title: string
  message_count: number
  reason?: string
}

export function toSession(response: SessionResponse): Session {
  return {
    id: String(response.id || ''),
    title: String(response.title || 'Untitled'),
    messageCount: Number(response.message_count || 0),
    createdAt: String(response.created_at || ''),
    updatedAt: String(response.updated_at || ''),
  }
}
