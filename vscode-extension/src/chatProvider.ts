import * as vscode from 'vscode';

export class ChatPanelProvider implements vscode.WebviewViewProvider {
  private _view?: vscode.WebviewView;
  private _abortController: AbortController | null = null;

  constructor(
    private readonly _extensionUri: vscode.Uri,
    private readonly _apiUrl: string
  ) {}

  resolveWebviewView(webviewView: vscode.WebviewView) {
    this._view = webviewView;
    webviewView.webview.options = { enableScripts: true };
    webviewView.webview.html = this._getHtml(webviewView.webview);

    webviewView.webview.onDidReceiveMessage(async (message) => {
      switch (message.type) {
        case 'send': {
          const text = message.text?.trim();
          if (!text) return;
          this._abortController = new AbortController();
          try {
            const res = await fetch(`${this._apiUrl}/api/start`, {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ message: text }),
              signal: this._abortController.signal,
            });
            const data = (await res.json()) as { request_id: string; session_id?: string };
            this._streamSSE(data.request_id, webviewView.webview);
          } catch (err: unknown) {
            if ((err as Error)?.name !== 'AbortError') {
              webviewView.webview.postMessage({ type: 'error', text: String(err) });
            }
          }
          break;
        }
        case 'abort': {
          this._abortController?.abort();
          webviewView.webview.postMessage({ type: 'event', event: 'done' });
          break;
        }
        case 'newSession': {
          try {
            const res = await fetch(`${this._apiUrl}/api/session/new`, {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: '{}',
            });
            webviewView.webview.postMessage({ type: 'event', event: 'sessionCreated' });
          } catch {
            // ignore
          }
          break;
        }
      }
    });
  }

  sendMessage(text: string) {
    this._view?.webview.postMessage({ type: 'send', text });
    this._view?.show?.(true);
  }

  private async _streamSSE(requestId: string, webview: vscode.Webview) {
    try {
      const res = await fetch(`${this._apiUrl}/api/stream?request_id=${requestId}`, {
        signal: this._abortController?.signal,
      });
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
            const dataStr = line.slice(6);
            try {
              const data = JSON.parse(dataStr);
              webview.postMessage({ type: 'event', event: currentEvent, data });
            } catch {
              webview.postMessage({ type: 'event', event: currentEvent, data: { text: dataStr } });
            }
            currentEvent = 'message';
          }
        }
      }
      webview.postMessage({ type: 'event', event: 'done' });
    } catch (err: unknown) {
      if ((err as Error)?.name !== 'AbortError') {
        webview.postMessage({ type: 'error', text: String(err) });
      }
    }
  }

  private _getHtml(webview: vscode.Webview) {
    const style = webview.cspSource;
    return `<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline';">
<style>
*{margin:0;padding:0;box-sizing:border-box}
body{font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',sans-serif;font-size:13px;background:var(--vscode-sideBar-background,#0d1117);color:var(--vscode-foreground,#c9d1d9);padding:8px;height:100vh;display:flex;flex-direction:column}
#messages{flex:1;overflow-y:auto;padding-bottom:8px}
.msg{margin-bottom:8px;padding:8px 10px;border-radius:6px;line-height:1.55;white-space:pre-wrap;word-break:break-word}
.msg.user{background:var(--vscode-textBlockQuote-background,#161b22);border-left:3px solid var(--vscode-textLink-foreground,#58a6ff)}
.msg.asst{border-left:3px solid #a371f7}
.msg.error{background:rgba(248,81,73,0.1);border-left:3px solid #f85149;color:#f85149}
.msg.tool{background:rgba(88,166,255,0.08);border-left:3px solid #58a6ff;font-family:var(--vscode-editor-font-family,monospace);font-size:12px}
.msg.tool_result{background:rgba(63,185,80,0.06);border-left:3px solid #3fb950;font-family:var(--vscode-editor-font-family,monospace);font-size:11px;max-height:200px;overflow-y:auto}
.msg pre{background:rgba(0,0,0,0.3);padding:8px;border-radius:4px;font-family:var(--vscode-editor-font-family,monospace);font-size:12px;overflow-x:auto;margin:4px 0}
.msg code{font-family:var(--vscode-editor-font-family,monospace);font-size:12px;background:rgba(0,0,0,0.2);padding:1px 4px;border-radius:3px}
.msg pre code{background:none;padding:0}
#input-area{display:flex;gap:4px}
#input{flex:1;background:var(--vscode-input-background,#161b22);border:1px solid var(--vscode-input-border,#30363d);border-radius:6px;padding:6px 8px;color:var(--vscode-input-foreground,#c9d1d9);font-size:12px;resize:none;outline:none;min-height:32px;font-family:inherit}
#input:focus{border-color:var(--vscode-focusBorder,#58a6ff)}
button{background:var(--vscode-button-secondaryBackground,#21262d);border:1px solid var(--vscode-button-secondaryBorder,#30363d);color:var(--vscode-button-secondaryForeground,#c9d1d9);border-radius:6px;padding:4px 10px;cursor:pointer;font-size:12px;white-space:nowrap}
button:hover{background:var(--vscode-button-secondaryHoverBackground,#30363d)}
button.primary{background:var(--vscode-button-background,#58a6ff);color:var(--vscode-button-foreground,#fff);border-color:var(--vscode-button-background,#58a6ff)}
button.primary:hover{background:var(--vscode-button-hoverBackground,#79b8ff)}
.cursor{display:inline-block;width:8px;height:14px;background:var(--vscode-textLink-foreground,#58a6ff);animation:blink .8s infinite;vertical-align:text-bottom}
@keyframes blink{0%,100%{opacity:1}50%{opacity:0}}
.spinner{display:inline-block;width:12px;height:12px;border:2px solid #30363d;border-top-color:#58a6ff;border-radius:50%;animation:spin .6s linear infinite;margin-right:6px;vertical-align:middle}
@keyframes spin{to{transform:rotate(360deg)}}
</style></head>
<body>
<div id="messages"></div>
<div id="input-area">
  <textarea id="input" rows="2" placeholder="向 Alaric 提问或描述任务..." onkeydown="onKeyDown(event)"></textarea>
  <button class="primary" onclick="send()" id="btnSend">发送</button>
  <button onclick="abort()" id="btnAbort" style="display:none">停止</button>
</div>
<script>
const vscode = acquireVsCodeApi();
let streamingEl = null;
let streamBuf = '';

function onKeyDown(e) {
  if(e.key==='Enter' && !e.shiftKey) {
    e.preventDefault();
    send();
  }
}

function escapeHtml(text) {
  const div = document.createElement('div');
  div.textContent = text;
  return div.innerHTML;
}

function renderMarkdown(text) {
  return text
    .replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;')
    .replace(/\\\`\\\`\\\`(\\w*)\\n([\\s\\S]*?)\\n\\\`\\\`\\\`/g, '<pre><code>$2</code></pre>')
    .replace(/\\\`([^\\\`]+)\\\`/g, '<code>$1</code>')
    .replace(/\\*\\*(.+?)\\*\\*/g, '<strong>$1</strong>')
    .replace(/\\n/g, '<br>');
}

function addMsg(role, text, extra) {
  const el = document.createElement('div');
  el.className = 'msg ' + role;
  if (role === 'asst') {
    el.innerHTML = renderMarkdown(text);
  } else {
    el.textContent = text;
  }
  if (extra) {
    const badge = document.createElement('span');
    badge.style.cssText = 'font-size:10px;opacity:0.6;margin-left:6px';
    badge.textContent = extra;
    el.prepend(badge);
  }
  document.getElementById('messages').appendChild(el);
  el.scrollIntoView({behavior:'smooth'});
  return el;
}

function send() {
  const inp = document.getElementById('input');
  const text = inp.value.trim();
  if(!text) return;
  addMsg('user', text);
  inp.value = '';
  const asst = addMsg('asst', '...');
  asst.id = 'streaming';
  streamingEl = asst;
  streamBuf = '';
  document.getElementById('btnSend').style.display='none';
  document.getElementById('btnAbort').style.display='';
  vscode.postMessage({type:'send', text});
}

function abort() {
  vscode.postMessage({type:'abort'});
  if(streamingEl) {
    streamingEl.innerHTML = '<span class="spinner"></span>' + (streamBuf || '(已停止)');
  }
  streamingEl = null;
  document.getElementById('btnSend').style.display='';
  document.getElementById('btnAbort').style.display='none';
}

window.addEventListener('message', e => {
  const msg = e.data;
  if(msg.type === 'event') {
    switch(msg.event) {
      case 'delta':
      case 'content_delta': {
        const text = typeof msg.data === 'string' ? msg.data : (msg.data?.text || msg.data?.delta || '');
        streamBuf += text;
        if(streamingEl) {
          streamingEl.innerHTML = renderMarkdown(streamBuf) + '<span class="cursor"></span>';
          streamingEl.scrollIntoView({behavior:'smooth'});
        }
        break;
      }
      case 'tool_call': {
        if(streamingEl && streamBuf) {
          streamingEl.innerHTML = renderMarkdown(streamBuf);
          streamingEl = null;
        }
        const name = msg.data?.name || msg.data?.tool_name || 'tool';
        addMsg('tool', '🔧 ' + name, 'tool');
        break;
      }
      case 'tool_result': {
        const content = msg.data?.content || msg.data?.result || '';
        const name = msg.data?.name || msg.data?.tool_name || '';
        addMsg('tool_result', content.substring(0, 500), name);
        break;
      }
      case 'thinking': {
        addMsg('asst', '💭 ' + (msg.data?.text || msg.data?.thinking || ''));
        break;
      }
      case 'done':
      case 'content_done': {
        if(streamingEl) {
          streamingEl.innerHTML = renderMarkdown(streamBuf);
          streamingEl = null;
        }
        document.getElementById('btnSend').style.display='';
        document.getElementById('btnAbort').style.display='none';
        break;
      }
      case 'error': {
        addMsg('error', msg.data?.message || msg.data?.text || String(msg.data));
        streamingEl = null;
        document.getElementById('btnSend').style.display='';
        document.getElementById('btnAbort').style.display='none';
        break;
      }
    }
  } else if(msg.type === 'error') {
    addMsg('error', msg.text);
    streamingEl = null;
    document.getElementById('btnSend').style.display='';
    document.getElementById('btnAbort').style.display='none';
  } else if(msg.type === 'send') {
    document.getElementById('input').value = msg.text;
    send();
  }
});
</script>
</body></html>`;
  }
}
