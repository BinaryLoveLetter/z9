// Alaric API client for VS Code extension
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
  async listSessions(): Promise<Array<{ id: string; title: string; message_count: number }>> {
    const res = await fetch(`${this.baseUrl}/api/sessions`);
    if (!res.ok) return [];
    return (await res.json()) as Array<{ id: string; title: string; message_count: number }>;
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
