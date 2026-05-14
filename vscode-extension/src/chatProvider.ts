import * as vscode from 'vscode';

export class ChatPanelProvider implements vscode.WebviewViewProvider {
  private _view?: vscode.WebviewView;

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
          const text = message.text;
          try {
            const res = await fetch(`${this._apiUrl}/api/start`, {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ message: text }),
            });
            const data = await res.json() as { request_id: string };
            this._streamResponse(data.request_id, webviewView.webview);
          } catch (err) {
            webviewView.webview.postMessage({ type: 'error', text: String(err) });
          }
          break;
        }
        case 'abort':
          // Abort handled by SSE controller
          break;
      }
    });
  }

  sendMessage(text: string) {
    this._view?.webview.postMessage({ type: 'send', text });
    this._view?.show?.(true);
  }

  private async _streamResponse(requestId: string, webview: vscode.Webview) {
    try {
      const res = await fetch(`${this._apiUrl}/api/stream?request_id=${requestId}`);
      if (!res.body) return;
      const reader = res.body.getReader();
      const decoder = new TextDecoder();
      let buffer = '';

      while (true) {
        const { done, value } = await reader.read();
        if (done) break;
        buffer += decoder.decode(value, { stream: true });
        const lines = buffer.split('\n');
        buffer = lines.pop() || '';

        for (const line of lines) {
          if (line.startsWith('data: ')) {
            try {
              const data = JSON.parse(line.slice(6));
              webview.postMessage({ type: 'event', event: 'message', data });
            } catch {
              webview.postMessage({ type: 'event', event: 'delta', data: { text: line.slice(6) } });
            }
          }
        }
      }
      webview.postMessage({ type: 'event', event: 'done', data: {} });
    } catch (err) {
      webview.postMessage({ type: 'error', text: String(err) });
    }
  }

  private _getHtml(webview: vscode.Webview) {
    return `<!DOCTYPE html>
<html lang="en">
<head><meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0">
<style>
*{margin:0;padding:0;box-sizing:border-box}
body{font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',sans-serif;background:#0d1117;color:#c9d1d9;padding:8px;overflow:hidden;height:100vh;display:flex;flex-direction:column}
#messages{flex:1;overflow-y:auto;padding-bottom:8px}
.msg{margin-bottom:8px;padding:8px;border-radius:6px;font-size:12px;line-height:1.5}
.msg.user{background:#161b22;border-left:3px solid #58a6ff}
.msg.asst{background:transparent;border-left:3px solid #a371f7}
.msg.error{background:rgba(248,81,73,0.1);border-left:3px solid #f85149}
.msg.tool{background:rgba(88,166,255,0.08);border-left:3px solid #58a6ff;font-family:monospace;font-size:11px}
#input-area{display:flex;gap:4px}
#input{flex:1;background:#161b22;border:1px solid #30363d;border-radius:6px;padding:6px 8px;color:#c9d1d9;font-size:12px;resize:none;outline:none;min-height:32px}
button{background:#21262d;border:1px solid #30363d;color:#c9d1d9;border-radius:6px;padding:4px 8px;cursor:pointer;font-size:12px}
button:hover{background:#30363d}
button.primary{background:#58a6ff;color:#fff;border-color:#58a6ff}
.cursor{display:inline-block;width:8px;height:14px;background:#58a6ff;animation:blink .8s infinite;vertical-align:text-bottom}
@keyframes blink{0%,100%{opacity:1}50%{opacity:0}}
</style></head>
<body>
<div id="messages"></div>
<div id="input-area">
  <textarea id="input" rows="2" placeholder="Message Alaric..." onkeydown="if(event.key==='Enter'&&!event.shiftKey){event.preventDefault();send()}"></textarea>
  <button class="primary" onclick="send()">Send</button>
  <button onclick="abort()">Stop</button>
</div>
<script>
const vscode = acquireVsCodeApi();
let streamingEl = null;
let streamBuf = '';
function addMsg(role, text) {
  const el = document.createElement('div');
  el.className = 'msg ' + role;
  el.textContent = text;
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
  vscode.postMessage({type:'send', text});
}
function abort() {
  vscode.postMessage({type:'abort'});
  if(streamingEl) streamingEl.textContent = streamBuf || '(stopped)';
  streamingEl = null;
}
window.addEventListener('message', e => {
  const msg = e.data;
  if(msg.type === 'event') {
    if(msg.event === 'delta') {
      const text = typeof msg.data === 'string' ? msg.data : (msg.data.text || '');
      streamBuf += text;
      if(streamingEl) {
        streamingEl.textContent = streamBuf;
        streamingEl.scrollIntoView({behavior:'smooth'});
      }
    } else if(msg.event === 'done') {
      streamingEl = null;
    }
  } else if(msg.type === 'error') {
    addMsg('error', msg.text);
    streamingEl = null;
  }
});
</script>
</body></html>`;
  }
}
