import * as vscode from 'vscode';
import { apiClient } from './apiClient';
import { DiffHandler } from './diffHandler';

interface ReviewArtifact {
  id: string;
  session_id: string;
  thread_id: string;
  files: string[];
  status: string;
}

interface PermissionRequest {
  id: string;
  request_id: string;
  tool_name: string;
  description: string;
  input: Record<string, unknown>;
}

export class ChatPanelProvider implements vscode.WebviewViewProvider {
  private _view?: vscode.WebviewView;
  private _abortController: AbortController | null = null;

  constructor(
    private readonly _extensionUri: vscode.Uri,
    private readonly _diffHandler?: DiffHandler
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
            const requestId = await apiClient.startTask(text);
            await apiClient.streamResponse(
              requestId,
              (event, data) => {
                webviewView.webview.postMessage({ type: 'event', event, data });
              },
              this._abortController.signal
            );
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
            await apiClient.newSession();
            webviewView.webview.postMessage({ type: 'event', event: 'sessionCreated' });
          } catch { /* ignore */ }
          break;
        }
        case 'listSessions': {
          try {
            const sessions = await apiClient.listSessions();
            webviewView.webview.postMessage({ type: 'sessions', data: sessions });
          } catch { /* ignore */ }
          break;
        }
        case 'permission': {
          const { requestId, permissionId, action } = message;
          try {
            await apiClient.resolvePermission(requestId, permissionId, action);
            webviewView.webview.postMessage({ type: 'permissionResolved', permissionId });
          } catch { /* ignore */ }
          break;
        }
      }
    });
  }

  sendMessage(text: string) {
    this._view?.webview.postMessage({ type: 'send', text });
    this._view?.show?.(true);
  }

  async showReviewDiff(sessionId: string, threadId: string, file: string) {
    try {
      const result = await apiClient.getReviewDiff(sessionId, threadId, file);
      if (result.ok && result.previewable) {
        if (!result.original || !result.modified) {
          vscode.window.showWarningMessage('Review diff missing original or modified content');
          return;
        }
        await this._diffHandler?.showDiff(result.original, result.modified, languageFromFile(file));
      } else {
        vscode.window.showWarningMessage(result.blocked_reason || result.error || 'Cannot preview file');
      }
    } catch (err) {
      vscode.window.showErrorMessage(`Failed to load review diff: ${err}`);
    }
  }

  async applyReview(sessionId: string, threadId: string, files?: string[]) {
    try {
      const result = await apiClient.applyReview(sessionId, threadId, files);
      if (result.ok) {
        vscode.window.showInformationMessage('Review changes applied');
      } else {
        vscode.window.showWarningMessage(result.error || 'Failed to apply changes');
      }
    } catch (err) {
      vscode.window.showErrorMessage(`Failed to apply review: ${err}`);
    }
  }

  async discardReview(sessionId: string, threadId: string) {
    try {
      const result = await apiClient.discardReview(sessionId, threadId);
      if (result.ok) {
        vscode.window.showInformationMessage('Review changes discarded');
      } else {
        vscode.window.showWarningMessage(result.error || 'Failed to discard changes');
      }
    } catch (err) {
      vscode.window.showErrorMessage(`Failed to discard review: ${err}`);
    }
  }

  private _getHtml(webview: vscode.Webview) {
    return `<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline';">
<style>
*{margin:0;padding:0;box-sizing:border-box}
body{font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',sans-serif;font-size:13px;background:var(--vscode-sideBar-background,#0d1117);color:var(--vscode-foreground,#c9d1d9);padding:8px;height:100vh;display:flex;flex-direction:column}
#toolbar{display:flex;gap:4px;margin-bottom:4px}
#toolbar button{font-size:10px;padding:2px 6px}
#messages{flex:1;overflow-y:auto;padding-bottom:8px}
.msg{margin-bottom:8px;padding:8px 10px;border-radius:6px;line-height:1.55;white-space:pre-wrap;word-break:break-word;font-size:12px}
.msg.user{background:var(--vscode-textBlockQuote-background,#161b22);border-left:3px solid var(--vscode-textLink-foreground,#58a6ff)}
.msg.asst{border-left:3px solid #a371f7}
.msg.error{background:rgba(248,81,73,0.1);border-left:3px solid #f85149;color:#f85149}
.msg.tool{background:rgba(88,166,255,0.08);border-left:3px solid #58a6ff;font-family:var(--vscode-editor-font-family,monospace);font-size:11px}
.msg.permission{background:rgba(210,153,34,0.1);border-left:3px solid #d29922;padding:10px}
.msg.permission .perm-actions{display:flex;gap:6px;margin-top:8px}
.msg.permission .perm-actions button{font-size:11px;padding:4px 10px;border-radius:4px}
.msg.permission .perm-actions button.allow{background:#238636;color:#fff;border-color:#238636}
.msg.permission .perm-actions button.deny{background:#da3633;color:#fff;border-color:#da3633}
.msg.permission .perm-actions button.allow-session{background:#58a6ff;color:#fff;border-color:#58a6ff}
.msg pre{background:rgba(0,0,0,0.3);padding:6px;border-radius:4px;font-family:var(--vscode-editor-font-family,monospace);font-size:11px;overflow-x:auto;margin:4px 0}
.msg code{font-family:var(--vscode-editor-font-family,monospace);font-size:11px;background:rgba(0,0,0,0.2);padding:1px 4px;border-radius:3px}
#input-area{display:flex;gap:4px}
#input{flex:1;background:var(--vscode-input-background,#161b22);border:1px solid var(--vscode-input-border,#30363d);border-radius:6px;padding:6px 8px;color:var(--vscode-input-foreground,#c9d1d9);font-size:12px;resize:none;outline:none;min-height:32px;font-family:inherit}
#input:focus{border-color:var(--vscode-focusBorder,#58a6ff)}
button{background:var(--vscode-button-secondaryBackground,#21262d);border:1px solid var(--vscode-button-secondaryBorder,#30363d);color:var(--vscode-button-secondaryForeground,#c9d1d9);border-radius:6px;padding:3px 8px;cursor:pointer;font-size:11px;white-space:nowrap}
button:hover{background:var(--vscode-button-secondaryHoverBackground,#30363d)}
button.primary{background:var(--vscode-button-background,#58a6ff);color:var(--vscode-button-foreground,#fff);border-color:var(--vscode-button-background,#58a6ff)}
.cursor{display:inline-block;width:8px;height:14px;background:var(--vscode-textLink-foreground,#58a6ff);animation:blink .8s infinite;vertical-align:text-bottom}
@keyframes blink{0%,100%{opacity:1}50%{opacity:0}}
.history-bar{display:flex;gap:2px;margin-bottom:4px;flex-wrap:wrap}
.history-bar button{font-size:9px;padding:1px 5px;border-radius:3px}
</style></head>
<body>
<div id="toolbar">
  <button onclick="newSession()" title="New Session">+ New</button>
  <button onclick="vscode.postMessage({type:'listSessions'})" title="Refresh">↻</button>
</div>
<div id="sessions" class="history-bar" style="display:none"></div>
<div id="messages"></div>
<div id="input-area">
  <textarea id="input" rows="2" placeholder="向 Alaric 提问..." onkeydown="onKeyDown(event)"></textarea>
  <button class="primary" onclick="send()" id="btnSend">发送</button>
  <button onclick="abort()" id="btnAbort" style="display:none">停止</button>
</div>
<script>
const vscode = acquireVsCodeApi();
let streamingEl = null;
let streamBuf = '';
let inputHistory = [];
let historyIdx = -1;

function onKeyDown(e) {
  if(e.key==='Enter' && !e.shiftKey) { e.preventDefault(); send(); }
  else if(e.key==='ArrowUp' && !e.target.value) {
    e.preventDefault();
    if(historyIdx < inputHistory.length-1) historyIdx++;
    e.target.value = inputHistory[inputHistory.length-1-historyIdx] || '';
  }
  else if(e.key==='ArrowDown') {
    e.preventDefault();
    if(historyIdx > 0) historyIdx--;
    e.target.value = historyIdx >= 0 ? inputHistory[inputHistory.length-1-historyIdx] : '';
  }
}

function escapeHtml(t) { const d=document.createElement('div'); d.textContent=t; return d.innerHTML; }
function escapeAttr(t) {
  return t.replace(/&/g,'&amp;').replace(/"/g,'&quot;').replace(/'/g,'&#39;').replace(/</g,'&lt;').replace(/>/g,'&gt;');
}
function renderMD(t) {
  return t.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/\x60([^\x60]+)\x60/g,'<code>$1</code>').replace(/\\n/g,'<br>');
}

function addMsg(role, text, extra) {
  const el = document.createElement('div');
  el.className = 'msg ' + role;
  el.innerHTML = role==='asst' ? renderMD(text) : escapeHtml(text);
  if(extra) { const b=document.createElement('span');b.style.cssText='font-size:10px;opacity:0.6;margin-left:4px';b.textContent=extra;el.prepend(b); }
  document.getElementById('messages').appendChild(el);
  el.scrollIntoView({behavior:'smooth'});
  return el;
}

function send() {
  const inp = document.getElementById('input');
  const text = inp.value.trim();
  if(!text) return;
  inputHistory.push(text);
  historyIdx = -1;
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
  if(streamingEl) streamingEl.innerHTML = renderMD(streamBuf) || '(stopped)';
  streamingEl = null;
  document.getElementById('btnSend').style.display='';
  document.getElementById('btnAbort').style.display='none';
}

function newSession() { vscode.postMessage({type:'newSession'}); }

window.addEventListener('message', e => {
  const msg = e.data;
  if(msg.type === 'event') {
    switch(msg.event) {
      case 'delta': case 'content_delta': {
        const t = typeof msg.data==='string' ? msg.data : (msg.data?.text||msg.data?.delta||'');
        streamBuf += t;
        if(streamingEl) { streamingEl.innerHTML = renderMD(streamBuf)+'<span class="cursor"></span>'; streamingEl.scrollIntoView({behavior:'smooth'}); }
        break;
      }
      case 'tool_call': {
        if(streamingEl&&streamBuf) { streamingEl.innerHTML=renderMD(streamBuf); streamingEl=null; }
        addMsg('tool','🔧 '+(msg.data?.name||msg.data?.tool_name||'tool'),'tool');
        break;
      }
      case 'permission': {
        if(streamingEl&&streamBuf) { streamingEl.innerHTML=renderMD(streamBuf); streamingEl=null; }
        const p = msg.data;
        addPermissionMsg(p);
        break;
      }
      case 'done': case 'content_done':
        if(streamingEl) { streamingEl.innerHTML=renderMD(streamBuf); streamingEl=null; }
        document.getElementById('btnSend').style.display='';
        document.getElementById('btnAbort').style.display='none';
        break;
      case 'error':
        addMsg('error', msg.data?.message||msg.data?.text||String(msg.data));
        streamingEl=null;
        document.getElementById('btnSend').style.display='';
        document.getElementById('btnAbort').style.display='none';
        break;
    }
  } else if(msg.type === 'error') {
    addMsg('error', msg.text); streamingEl=null;
  } else if(msg.type === 'send') {
    document.getElementById('input').value = msg.text; send();
  } else if(msg.type === 'sessions') {
    const el = document.getElementById('sessions');
    el.style.display='block';
    el.innerHTML = (msg.data||[]).map(s => '<button onclick="vscode.postMessage({type:\'send\',text:\'restore session '+escapeAttr(s.id)+'\'})">'+escapeHtml(s.title||'Untitled')+' ('+s.message_count+')</button>').join('');
  } else if(msg.type === 'permissionResolved') {
    const el = document.getElementById('perm-'+msg.permissionId);
    if(el) el.remove();
  }
});

function addPermissionMsg(p) {
  const el = document.createElement('div');
  el.className = 'msg permission';
  el.id = 'perm-'+p.id;
  const inputStr = JSON.stringify(p.input||{}, null, 2);
  const reason = p.reason || p.rule || '';
  const preview = p.preview || '';
  el.innerHTML = '<div><b>🔒 权限请求: '+escapeHtml(p.tool_name)+'</b></div>'
    +(reason ? '<div>'+escapeHtml(reason)+'</div>' : '')
    +(preview ? '<div>'+escapeHtml(preview)+'</div>' : '')
    +'<pre>'+escapeHtml(inputStr)+'</pre>'
    +'<div class="perm-actions">'
    +'<button class="allow" onclick="resolvePerm(\\''+p.request_id+'\\',\\''+p.id+'\\',\\'allow\\')">允许</button>'
    +'<button class="deny" onclick="resolvePerm(\\''+p.request_id+'\\',\\''+p.id+'\\',\\'deny\\')">拒绝</button>'
    +'<button class="allow-session" onclick="resolvePerm(\\''+p.request_id+'\\',\\''+p.id+'\\',\\'allow_session\\')">本次会话允许</button>'
    +'</div>';
  document.getElementById('messages').appendChild(el);
  el.scrollIntoView({behavior:'smooth'});
}

function resolvePerm(requestId, permissionId, action) {
  vscode.postMessage({type:'permission', requestId, permissionId, action});
}
</script>
</body></html>`;
  }
}

function languageFromFile(file: string): string {
  const lower = file.toLowerCase();
  if (lower.endsWith('.ts')) return 'typescript';
  if (lower.endsWith('.tsx')) return 'typescriptreact';
  if (lower.endsWith('.js')) return 'javascript';
  if (lower.endsWith('.jsx')) return 'javascriptreact';
  if (lower.endsWith('.go')) return 'go';
  if (lower.endsWith('.py')) return 'python';
  if (lower.endsWith('.ps1')) return 'powershell';
  if (lower.endsWith('.md')) return 'markdown';
  if (lower.endsWith('.json')) return 'json';
  return 'plaintext';
}
