import * as vscode from 'vscode';

export class InlineCompletionProvider implements vscode.InlineCompletionItemProvider {
  private _debounceTimer: ReturnType<typeof setTimeout> | null = null;

  constructor(private readonly _apiUrl: string) {}

  async provideInlineCompletionItems(
    document: vscode.TextDocument,
    position: vscode.Position
  ): Promise<vscode.InlineCompletionItem[]> {
    // Skip large files
    if (document.lineCount > 500) return [];
    // Skip if typing very fast (debounce)
    if (this._debounceTimer) return [];
    this._debounceTimer = setTimeout(() => { this._debounceTimer = null; }, 300);

    const line = position.line;
    const prefix = document.lineAt(line).text.substring(0, position.character);
    // Only trigger when at least 3 chars typed or on empty line
    if (prefix.trim().length < 3 && prefix.trim().length > 0) return [];

    try {
      const code = document.getText();
      const cursorOffset = document.offsetAt(position);
      const context = code.substring(Math.max(0, cursorOffset - 500), cursorOffset);
      const suffix = code.substring(cursorOffset, Math.min(code.length, cursorOffset + 200));

      const res = await fetch(`${this._apiUrl}/api/start`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          message: `Complete the code at the cursor. Only output the completion, no explanation.\n\nFile context:\n\`\`\`\n${context}[CURSOR]${suffix}\n\`\`\``,
        }),
      });

      const data = await res.json() as { request_id: string };
      const completion = await this._waitForCompletion(data.request_id);
      if (!completion || completion.length < 2) return [];

      return [new vscode.InlineCompletionItem(completion)];
    } catch {
      return [];
    }
  }

  private async _waitForCompletion(requestId: string): Promise<string | null> {
    for (let i = 0; i < 20; i++) {
      try {
        const res = await fetch(`${this._apiUrl}/api/poll?request_id=${requestId}&after=0`);
        const data = await res.json() as { events?: Array<{ type: string; data?: { text?: string } }>; done?: boolean };
        if (data.events) {
          for (const ev of data.events) {
            if (ev.type === 'delta' && ev.data?.text) {
              // Continue polling
            }
          }
        }
        if (data.done) {
          // Collect all text from events
          const res2 = await fetch(`${this._apiUrl}/api/poll?request_id=${requestId}&after=0`);
          const data2 = await res2.json() as { events?: Array<{ type: string; data?: { text?: string } }> };
          if (data2.events) {
            return data2.events
              .filter((e) => e.type === 'delta')
              .map((e) => e.data?.text || '')
              .join('')
              .trim() || null;
          }
          return null;
        }
      } catch { return null; }
      await new Promise((r) => setTimeout(r, 300));
    }
    return null;
  }
}
