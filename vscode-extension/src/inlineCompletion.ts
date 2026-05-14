import * as vscode from 'vscode';

export class InlineCompletionProvider implements vscode.InlineCompletionItemProvider {
  private _lastCall = 0;
  private _debounceMs = 300;

  constructor(private readonly _apiUrl: string) {}

  async provideInlineCompletionItems(
    document: vscode.TextDocument,
    position: vscode.Position,
    _context: vscode.InlineCompletionContext,
    _token: vscode.CancellationToken
  ): Promise<vscode.InlineCompletionItem[]> {
    // Skip large files
    if (document.lineCount > 500) return [];

    // Debounce: only trigger after user stops typing for 300ms
    const now = Date.now();
    this._lastCall = now;
    await new Promise((r) => setTimeout(r, this._debounceMs));
    if (this._lastCall !== now) return []; // Another call came in during wait

    const line = position.line;
    const prefix = document.lineAt(line).text.substring(0, position.character);
    // Need at least 3 chars typed
    if (prefix.trim().length < 3) return [];

    try {
      const code = document.getText();
      const cursorOffset = document.offsetAt(position);
      const context = code.substring(Math.max(0, cursorOffset - 500), cursorOffset);
      const suffix = code.substring(cursorOffset, Math.min(code.length, cursorOffset + 200));

      // Detect language
      const lang = document.languageId || '';

      const res = await fetch(`${this._apiUrl}/api/start`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          message: `Complete ONLY the code at [CURSOR]. Return ONLY the completion text, no explanation, no markdown.\n\nLanguage: ${lang}\n\nContext:\n\`\`\`${lang}\n${context}[CURSOR]${suffix}\n\`\`\``,
        }),
      });

      if (!res.ok) return [];
      const data = (await res.json()) as { request_id: string };
      const completion = await this._waitForCompletion(data.request_id);
      if (!completion || completion.length < 2) return [];

      // Clean: remove code fences if present
      const cleaned = completion
        .replace(/^```[\s\S]*?\n/, '')
        .replace(/\n```$/, '')
        .trim();

      if (cleaned.length < 2) return [];

      return [new vscode.InlineCompletionItem(cleaned)];
    } catch {
      return [];
    }
  }

  private async _waitForCompletion(requestId: string): Promise<string | null> {
    const start = Date.now();
    const timeout = 15000; // 15s max

    while (Date.now() - start < timeout) {
      try {
        const res = await fetch(`${this._apiUrl}/api/poll?request_id=${requestId}&after=0`);
        const data = (await res.json()) as {
          events?: Array<{ type: string; data?: { text?: string } }>;
          done?: boolean;
        };
        if (data.done && data.events) {
          return data.events
            .filter((e) => e.type === 'delta')
            .map((e) => e.data?.text || '')
            .join('')
            .trim() || null;
        }
      } catch {
        return null;
      }
      await new Promise((r) => setTimeout(r, 500));
    }
    return null;
  }
}
