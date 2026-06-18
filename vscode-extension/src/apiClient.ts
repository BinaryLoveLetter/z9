import type { RecentFailedValidation } from './contextBuilder';

// Alaric API client for VS Code extension
export interface SessionInfo {
  id: string;
  title: string;
  message_count: number;
  updated_at?: number;
}

export interface SessionEvent {
  id?: string;
  type: string;
  thread_id?: string;
  position?: number;
  data?: unknown;
  created_at?: string;
}

export class ApiClient {
  private baseUrl: string;

  constructor(baseUrl?: string) {
    this.baseUrl = (baseUrl || 'http://127.0.0.1:9876').replace(/\/$/, '');
  }

  setBaseUrl(url: string) {
    this.baseUrl = url.replace(/\/$/, '');
  }

  getBaseUrl(): string {
    return this.baseUrl;
  }

  // Check if server is reachable
  async ping(): Promise<boolean> {
    try {
      const res = await fetch(`${this.baseUrl}/ping`);
      return res.ok;
    } catch {
      return false;
    }
  }

  // Start a chat task
  async startTask(message: string): Promise<string> {
    const res = await fetch(`${this.baseUrl}/api/start`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ message }),
    });
    if (!res.ok) throw new Error(`start failed: ${res.status}`);
    const data = (await res.json()) as { request_id: string };
    return data.request_id;
  }

  // Stream SSE events
  async streamResponse(
    requestId: string,
    onEvent: (event: string, data: unknown) => void,
    signal?: AbortSignal
  ): Promise<void> {
    const res = await fetch(`${this.baseUrl}/api/stream?request_id=${requestId}`, { signal });
    if (!res.body) return;
    const reader = res.body.getReader();
    const decoder = new TextDecoder();
    let buffer = '';
    let currentEvent = 'message';

    while (true) {
      const { done, value } = await reader.read();
      if (done) break;
      buffer += decoder.decode(value, { stream: true });
      const lines = buffer.split('\n');
      buffer = lines.pop() || '';

      for (const line of lines) {
        if (line.startsWith('event: ')) {
          currentEvent = line.slice(7).trim();
        } else if (line.startsWith('data: ')) {
          try {
            const data = JSON.parse(line.slice(6));
            onEvent(currentEvent, data);
          } catch {
            onEvent(currentEvent, { text: line.slice(6) });
          }
          currentEvent = 'message';
        }
      }
    }
    onEvent('done', {});
  }

  // List sessions
  async listSessions(): Promise<SessionInfo[]> {
    const res = await fetch(`${this.baseUrl}/api/sessions`);
    if (!res.ok) return [];
    const data = await res.json();
    const sessions = Array.isArray(data) ? data : Array.isArray(data?.sessions) ? data.sessions : [];
    return sessions.map((session: unknown) => normalizeSession(session)).filter((session: SessionInfo | null): session is SessionInfo => session !== null);
  }

  // Create new session
  async newSession(): Promise<string> {
    const res = await fetch(`${this.baseUrl}/api/session/new`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: '{}',
    });
    const data = (await res.json()) as { id?: string };
    return data.id || '';
  }

  // Get status
  async getStatus(): Promise<Record<string, unknown>> {
    const res = await fetch(`${this.baseUrl}/api/status`);
    if (!res.ok) return {};
    return (await res.json()) as Record<string, unknown>;
  }

  async getSessionEvents(sessionId: string, limit = 80): Promise<SessionEvent[]> {
    const res = await fetch(
      `${this.baseUrl}/api/session/events?session_id=${encodeURIComponent(sessionId)}&limit=${encodeURIComponent(String(limit))}`
    );
    if (!res.ok) return [];
    const data = await res.json();
    const events = Array.isArray(data?.events) ? data.events : [];
    return events.map((event: unknown) => normalizeSessionEvent(event)).filter((event: SessionEvent | null): event is SessionEvent => event !== null);
  }

  async getRecentFailedValidation(): Promise<RecentFailedValidation | null> {
    try {
      const sessions = await this.listSessions();
      const recentSessions = [...sessions]
        .sort((left, right) => (right.updated_at || 0) - (left.updated_at || 0))
        .slice(0, 5);
      for (const session of recentSessions) {
        const events = await this.getSessionEvents(session.id, 120);
        const failure = extractRecentFailedValidation(session.id, events);
        if (failure) return failure;
      }
      return null;
    } catch {
      return null;
    }
  }

  // Resolve permission request
  async resolvePermission(
    requestId: string,
    permissionId: string,
    action: 'allow' | 'deny' | 'allow_session'
  ): Promise<boolean> {
    try {
      const res = await fetch(`${this.baseUrl}/api/permission`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          request_id: requestId,
          permission_id: permissionId,
          action,
        }),
      });
      return res.ok;
    } catch {
      return false;
    }
  }

  // Get review diff for a file
  async getReviewDiff(
    sessionId: string,
    threadId: string,
    file: string
  ): Promise<{
    ok: boolean;
    file?: string;
    original?: string;
    modified?: string;
    previewable?: boolean;
    can_apply?: boolean;
    blocked_reason?: string;
    worktree?: string;
    error?: string;
  }> {
    try {
      const res = await fetch(
        `${this.baseUrl}/api/review/diff?session_id=${encodeURIComponent(sessionId)}&thread_id=${encodeURIComponent(threadId)}&file=${encodeURIComponent(file)}`
      );
      return (await res.json()) as {
        ok: boolean;
        file?: string;
        original?: string;
        modified?: string;
        previewable?: boolean;
        can_apply?: boolean;
        blocked_reason?: string;
        worktree?: string;
        error?: string;
      };
    } catch {
      return { ok: false, error: 'fetch failed' };
    }
  }

  // Apply review changes
  async applyReview(
    sessionId: string,
    threadId: string,
    files?: string[]
  ): Promise<{ ok: boolean; error?: string }> {
    try {
      const res = await fetch(`${this.baseUrl}/api/review/apply`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          session_id: sessionId,
          thread_id: threadId,
          files,
        }),
      });
      return (await res.json()) as { ok: boolean; error?: string };
    } catch {
      return { ok: false, error: 'fetch failed' };
    }
  }

  // Discard review changes
  async discardReview(
    sessionId: string,
    threadId: string
  ): Promise<{ ok: boolean; error?: string }> {
    try {
      const res = await fetch(`${this.baseUrl}/api/review/discard`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          session_id: sessionId,
          thread_id: threadId,
        }),
      });
      return (await res.json()) as { ok: boolean; error?: string };
    } catch {
      return { ok: false, error: 'fetch failed' };
    }
  }
}

// Singleton
export const apiClient = new ApiClient();

function normalizeSession(value: unknown): SessionInfo | null {
  const session = asRecord(value);
  const id = stringValue(session.id);
  if (!id) return null;
  return {
    id,
    title: stringValue(session.title) || id,
    message_count: numberValue(session.message_count ?? session.count),
    updated_at: optionalNumber(session.updated_at),
  };
}

function normalizeSessionEvent(value: unknown): SessionEvent | null {
  const event = asRecord(value);
  const type = stringValue(event.type);
  if (!type) return null;
  return {
    id: stringValue(event.id) || undefined,
    type,
    thread_id: stringValue(event.thread_id) || undefined,
    position: optionalNumber(event.position),
    data: event.data,
    created_at: stringValue(event.created_at) || undefined,
  };
}

function extractRecentFailedValidation(sessionId: string, events: SessionEvent[]): RecentFailedValidation | null {
  for (const event of [...events].reverse()) {
    const data = asRecord(event.data);
    if (event.type === 'run.report') {
      const validation = asRecord(data.validation);
      const status = stringValue(validation.status).toLowerCase();
      if (status === 'failed') {
        return {
          sessionId,
          runId: stringValue(data.run_id || event.thread_id) || undefined,
          status,
          command: firstValidationCommand(validation),
          summary: stringValue(validation.message || data.summary) || undefined,
        };
      }
    }
    if (event.type === 'run.artifact' && stringValue(data.artifact_type) === 'validation_evidence') {
      const status = stringValue(data.status).toLowerCase();
      if (status === 'failed') {
        return {
          sessionId,
          runId: stringValue(data.run_id || event.thread_id) || undefined,
          status,
          command: firstValidationCommand(data),
          summary: stringValue(data.summary || data.next_action) || undefined,
        };
      }
    }
  }
  return null;
}

function firstValidationCommand(value: Record<string, unknown>): string | undefined {
  for (const key of ['results', 'executed', 'recommended']) {
    const items = Array.isArray(value[key]) ? value[key] as unknown[] : [];
    for (const item of items) {
      const record = asRecord(item);
      const status = stringValue(record.status).toLowerCase();
      const command = stringValue(record.command);
      if (command && (!status || status === 'failed')) return command;
    }
  }
  return undefined;
}

function asRecord(value: unknown): Record<string, unknown> {
  return value && typeof value === 'object' && !Array.isArray(value) ? value as Record<string, unknown> : {};
}

function stringValue(value: unknown): string {
  return typeof value === 'string' ? value : value == null ? '' : String(value);
}

function numberValue(value: unknown): number {
  const number = Number(value);
  return Number.isFinite(number) ? number : 0;
}

function optionalNumber(value: unknown): number | undefined {
  const number = Number(value);
  return Number.isFinite(number) ? number : undefined;
}
