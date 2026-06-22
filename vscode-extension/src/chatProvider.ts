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
  private static readonly STORAGE_KEY = 'alaric.chatMessages';

  constructor(
    private readonly _extensionUri: vscode.Uri,
    private readonly _diffHandler?: DiffHandler,
    private readonly _context?: vscode.ExtensionContext
  ) {}

  // 从 workspaceState 加载跨会话持久化的消息
  private async _loadPersistedMessages(): Promise<Array<{role: string; text: string; extra?: string}>> {
    if (!this._context) return [];
    try {
      const data = this._context.workspaceState.get<string>(ChatPanelProvider.STORAGE_KEY);
      if (!data) return [];
      const parsed = JSON.parse(data);
      return Array.isArray(parsed) ? parsed : [];
    } catch { return []; }
  }

  // 保存消息到 workspaceState（跨会话持久化）
  private async _savePersistedMessages(messages: Array<{role: string; text: string; extra?: string}>): Promise<void> {
    if (!this._context) return;
    try {
      // 限制最多 200 条，避免存储过大
      const trimmed = messages.slice(-200);
      this._context.workspaceState.update(ChatPanelProvider.STORAGE_KEY, JSON.stringify(trimmed));
    } catch { /* ignore */ }
  }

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
        case 'loadHistory': {
          // webview 加载时请求跨会话持久化的消息
          const persisted = await this._loadPersistedMessages();
          if (persisted.length > 0) {
            webviewView.webview.postMessage({ type: 'historyLoaded', data: persisted });
          }
          break;
        }
        case 'saveHistory': {
          // webview 消息完成时保存到 workspaceState
          await this._savePersistedMessages(message.messages || []);
          break;
        }
      }
    });
  }

  sendMessage(text: string) {
    this._view?.webview.postMessage({ type: 'send', text });
    this._view?.show?.(true);
  }

  // 显示系统消息（如"变更已接受，正在运行验证"），不触发 LLM 请求
  addSystemMessage(text: string) {
    this._view?.webview.postMessage({ type: 'system', text });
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
.msg{margin-bottom:8px;padding:8px 10px;border-radius:6px;line-height:1.55;white-space:pre-wrap;word-break:break-word;font-size:12px;position:relative}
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
.msg pre{background:rgba(0,0,0,0.3);padding:6px;border-radius:4px;font-family:var(--vscode-editor-font-family,monospace);font-size:11px;overflow-x:auto;margin:4px 0;position:relative}
.msg code{font-family:var(--vscode-editor-font-family,monospace);font-size:11px;background:rgba(0,0,0,0.2);padding:1px 4px;border-radius:3px}
.msg pre code{background:none;padding:0}
/* 语法高亮配色，使用 VS Code 主题变量 */
.msg .hl-keyword{color:var(--vscode-symbolIcon-keywordForeground,#569cd6);font-weight:600}
.msg .hl-string{color:var(--vscode-symbolIcon-stringForeground,#ce9178)}
.msg .hl-comment{color:var(--vscode-editor-foreground,#6a9955);opacity:0.6;font-style:italic}
.msg .hl-number{color:var(--vscode-symbolIcon-numberForeground,#b5cea8)}
.msg pre .code-copy-btn{position:absolute;top:2px;right:2px;display:none;padding:1px 5px;font-size:10px;border-radius:3px;background:var(--vscode-button-secondaryBackground,#21262d);border:1px solid var(--vscode-button-secondaryBorder,#30363d);color:var(--vscode-button-secondaryForeground,#c9d1d9);cursor:pointer;z-index:1}
.msg pre:hover .code-copy-btn{display:block}
.msg pre .code-copy-btn:hover{background:var(--vscode-button-secondaryHoverBackground,#30363d)}
.msg ul,.msg ol{margin:4px 0;padding-left:20px}
.msg li{margin:2px 0}
.msg h1,.msg h2,.msg h3,.msg h4,.msg h5,.msg h6{margin:6px 0 3px;font-weight:600;line-height:1.3}
.msg h1{font-size:15px}
.msg h2{font-size:14px}
.msg h3{font-size:13px}
.msg h4,.msg h5,.msg h6{font-size:12px}
.msg a{color:var(--vscode-textLink-foreground,#58a6ff);text-decoration:none}
.msg a:hover{text-decoration:underline}
.msg blockquote{margin:4px 0;padding:2px 10px;border-left:3px solid var(--vscode-textBlockQuote-border,#58a6ff);background:var(--vscode-textBlockQuote-background,rgba(88,166,255,0.08));color:var(--vscode-textBlockQuote-foreground,#c9d1d9)}
.msg table{border-collapse:collapse;margin:4px 0;font-size:11px}
.msg th,.msg td{border:1px solid var(--vscode-editorWidget-border,#30363d);padding:3px 8px;text-align:left}
.msg th{background:var(--vscode-editorGutter-commentRangeForeground,rgba(255,255,255,0.06));font-weight:600}
.msg tbody tr:nth-child(even){background:rgba(255,255,255,0.03)}
.msg hr{border:none;border-top:1px solid var(--vscode-editorWidget-border,#30363d);margin:8px 0}
.msg .task-list{list-style:none;padding-left:8px;margin:4px 0}
.msg .task-list li{margin:2px 0;display:flex;align-items:flex-start;gap:4px}
.msg .task-list input[type="checkbox"]{margin:2px 4px 0 0;accent-color:var(--vscode-checkbox-background,#58a6ff)}
.msg strong{font-weight:600;color:var(--vscode-foreground,inherit)}
.msg em{font-style:italic}
.msg del{text-decoration:line-through;opacity:0.7}
.msg .copy-btn{position:absolute;top:4px;right:4px;display:none;padding:2px 6px;font-size:10px;border-radius:4px;background:var(--vscode-button-secondaryBackground,#21262d);border:1px solid var(--vscode-button-secondaryBorder,#30363d);color:var(--vscode-button-secondaryForeground,#c9d1d9);cursor:pointer}
.msg:hover .copy-btn{display:block}
.msg .copy-btn:hover{background:var(--vscode-button-secondaryHoverBackground,#30363d)}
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
  <button onclick="clearMessages()" title="清空当前对话">🗑</button>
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

// 消息持久化：使用 vscode.getState/setState 在 webview 重建时保留历史
let messages = [];
const MAX_PERSISTED_MESSAGES = 200; // 限制持久化消息数量，避免内存占用过大

function saveMessages() {
  try { vscode.setState({ messages: messages.slice(-MAX_PERSISTED_MESSAGES) }); } catch(e) { /* ignore */ }
}

function loadMessages() {
  try {
    const state = vscode.getState();
    if (state && Array.isArray(state.messages)) {
      messages = state.messages;
      messages.forEach(m => {
        if (m.role === 'streaming') return; // 跳过未完成的流式消息
        const el = document.createElement('div');
        el.className = 'msg ' + m.role;
        el.innerHTML = m.role === 'asst' ? renderMD(m.text) : escapeHtml(m.text);
        if (m.extra) { const b = document.createElement('span'); b.style.cssText='font-size:10px;opacity:0.6;margin-left:4px'; b.textContent = m.extra; el.prepend(b); }
        // 复制按钮
        const copyBtn = document.createElement('button');
        copyBtn.className = 'copy-btn';
        copyBtn.textContent = '复制';
        copyBtn.onclick = () => {
          navigator.clipboard.writeText(m.text).then(() => {
            copyBtn.textContent = '已复制';
            setTimeout(() => { copyBtn.textContent = '复制'; }, 1500);
          }).catch(() => {
            copyBtn.textContent = '复制失败';
            setTimeout(() => { copyBtn.textContent = '复制'; }, 1500);
          });
        };
        el.appendChild(copyBtn);
        // 代码块复制按钮
        el.querySelectorAll('pre').forEach(pre => {
          const btn = document.createElement('button');
          btn.className = 'code-copy-btn';
          btn.textContent = '复制';
          btn.onclick = () => {
            const code = pre.querySelector('code');
            const codeText = code ? code.textContent : pre.textContent;
            navigator.clipboard.writeText(codeText).then(() => {
              btn.textContent = '已复制';
              setTimeout(() => { btn.textContent = '复制'; }, 1500);
            }).catch(() => {
              btn.textContent = '复制失败';
              setTimeout(() => { btn.textContent = '复制'; }, 1500);
            });
          };
          pre.appendChild(btn);
        });
        document.getElementById('messages').appendChild(el);
      });
    }
  } catch(e) { /* ignore */ }
}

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

// 轻量级语法高亮：支持 JS/TS/Python/Go 的关键字、字符串、注释、数字高亮
// 使用占位符方式按优先级处理，避免注释/字符串中的关键字被错误高亮
const HL_KEYWORDS = {
  javascript: ['if','else','for','while','do','switch','case','break','continue','return','function','const','let','var','class','extends','new','this','super','import','export','from','default','try','catch','finally','throw','typeof','instanceof','in','of','async','await','yield','delete','void','null','undefined','true','false'],
  typescript: ['if','else','for','while','do','switch','case','break','continue','return','function','const','let','var','class','extends','new','this','super','import','export','from','default','try','catch','finally','throw','typeof','instanceof','in','of','async','await','yield','delete','void','null','undefined','true','false','interface','type','enum','namespace','public','private','protected','readonly','static','abstract','implements','declare','as','is','keyof','infer','never','unknown','any','string','number','boolean','object','symbol','bigint'],
  python: ['def','class','if','elif','else','for','while','break','continue','return','import','from','as','try','except','finally','raise','with','lambda','yield','global','nonlocal','pass','del','assert','in','not','and','or','is','None','True','False','self','cls'],
  go: ['break','case','chan','const','continue','default','defer','else','fallthrough','for','func','go','goto','if','import','interface','map','package','range','return','select','struct','switch','type','var','nil','true','false','iota']
};
function highlightCode(code, lang) {
  // 先转义 HTML
  let html = code.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;');
  // 确定关键字列表（默认 JS）
  const kw = HL_KEYWORDS[lang] || HL_KEYWORDS.javascript;
  const kwRegex = new RegExp('\\b(' + kw.join('|') + ')\\b', 'g');
  // 占位符数组，按优先级处理避免重复匹配
  const tokens = [];
  const placeholder = (text) => { tokens.push(text); return '\u0002' + (tokens.length - 1) + '\u0002'; };
  // 1. 注释（最高优先级）
  // 多行注释 /*...*/
  html = html.replace(/\/\*[\s\S]*?\*\//g, (m) => placeholder('<span class="hl-comment">'+m+'</span>'));
  // 单行注释 //... 或 #...（Python 用 #）
  if (lang === 'python') {
    html = html.replace(/#[^\n]*/g, (m) => placeholder('<span class="hl-comment">'+m+'</span>'));
  } else {
    html = html.replace(/\/\/[^\n]*/g, (m) => placeholder('<span class="hl-comment">'+m+'</span>'));
  }
  // 2. 字符串（双引号、单引号、模板字符串）
  html = html.replace(/"(?:[^"\\]|\\.)*"/g, (m) => placeholder('<span class="hl-string">'+m+'</span>'));
  html = html.replace(/'(?:[^'\\]|\\.)*'/g, (m) => placeholder('<span class="hl-string">'+m+'</span>'));
  html = html.replace(/\\x60(?:[^\\x60\\\\]|\\\\.)*\\x60/g, (m) => placeholder('<span class="hl-string">'+m+'</span>'));
  // 3. 关键字
  html = html.replace(kwRegex, (m) => placeholder('<span class="hl-keyword">'+m+'</span>'));
  // 4. 数字
  html = html.replace(/\b(\d+\.?\d*)\b/g, (m) => placeholder('<span class="hl-number">'+m+'</span>'));
  // 5. 恢复占位符
  html = html.replace(/\u0002(\d+)\u0002/g, (_, idx) => tokens[parseInt(idx)]);
  return html;
}
function renderMD(t) {
  // 用占位符替换代码块，处理后再恢复（避免代码块内的换行被 <br> 替换）
  const blocks = [];
  let html = t.replace(/\x60\x60\x60(\\w*)\\n([\\s\\S]*?)\x60\x60\x60/g, (_, lang, code) => {
    // 应用语法高亮（highlightCode 内部会先转义 HTML）
    const highlighted = highlightCode(code, lang);
    blocks.push('<pre><code>' + highlighted + '</code></pre>');
    return '\\u0001' + (blocks.length - 1) + '\\u0001';
  });
  // 转义剩余文本
  html = html.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;');
  // 行内代码替换
  html = html.replace(/\x60([^\x60]+)\x60/g,'<code>$1</code>');
  // 换行替换
  html = html.replace(/\\n/g,'<br>');
  // 任务列表替换：连续的 - [ ] item 或 - [x] item 合并为 <ul class="task-list">
  // 必须在列表替换前处理，避免被列表正则匹配为普通列表项
  html = html.replace(/(<br>)?([-*] \[[ x]\] [^<]+(?:<br>[-*] \[[ x]\] [^<]+)*)/g, (match, br, content) => {
    if (!/^[-*] \[[ x]\] /.test(content)) return match;
    const itemRegex = /[-*] \[([ x])\] ([^<]+)/g;
    const items = [];
    let m;
    while ((m = itemRegex.exec(content)) !== null) {
      items.push({ checked: m[1] === 'x', text: m[2].trim() });
    }
    if (items.length === 0) return match;
    return (br || '') + '<ul class="task-list">' + items.map(item =>
      '<li><input type="checkbox" disabled' + (item.checked ? ' checked' : '') + '> ' + item.text + '</li>'
    ).join('') + '</ul>';
  });
  // 列表替换：连续的列表项合并为 <ul> 或 <ol>
  html = html.replace(/((?:<br>(?:[-*]|\\d+\\.) [^<]+)+)/g, (match) => {
    const items = match.split(/<br>(?:[-*]|\\d+\\.) /).filter(s => s.trim()).map(s => s.trim());
    const isOrdered = /<br>\\d+\\. /.test(match);
    const tag = isOrdered ? 'ol' : 'ul';
    return '<' + tag + '>' + items.map(item => '<li>' + item + '</li>').join('') + '</' + tag + '>';
  });
  // 引用替换：连续的 > text 合并为 <blockquote>（转义后 > 变成 &gt;）
  html = html.replace(/(<br>)?(&gt; [^<]+(?:<br>&gt; [^<]+)*)/g, (match, br) => {
    const cleaned = match.replace(/^<br>/, '');
    const lines = cleaned.split(/<br>&gt; /).map(s => s.trim()).filter(s => s);
    return (br || '') + '<blockquote>' + lines.join('<br>') + '</blockquote>';
  });
  // 表格替换：连续的 | 开头行，第二行是分隔行（只包含 -、:、|、空格）
  html = html.replace(/(<br>)?(\\|[^<]+(?:<br>\\|[^<]+)+)/g, (match, br, content) => {
    const lines = content.split(/<br>\\|/).map(s => '|' + s.trim());
    if (lines.length < 2) return match;
    const separator = lines[1].replace(/^\\|/, '').replace(/\\|$/, '').trim();
    if (!/^[\\s-:|]+$/.test(separator)) return match;
    const headerCells = lines[0].replace(/^\\|/, '').replace(/\\|$/, '').split('|').map(c => c.trim());
    const dataRows = lines.slice(2).map(row =>
      row.replace(/^\\|/, '').replace(/\\|$/, '').split('|').map(c => c.trim())
    );
    let table = (br || '') + '<table><thead><tr>';
    headerCells.forEach(cell => { table += '<th>' + cell + '</th>'; });
    table += '</tr></thead><tbody>';
    dataRows.forEach(row => {
      table += '<tr>';
      row.forEach(cell => { table += '<td>' + cell + '</td>'; });
      table += '</tr>';
    });
    table += '</tbody></table>';
    return table;
  });
  // 标题替换：# title → <h1>title</h1>，支持 1-6 级
  html = html.replace(/<br>(#{1,6}) ([^<]+)/g, (_, hashes, text) => {
    const level = hashes.length;
    return '<br><h' + level + '>' + text + '</h' + level + '>';
  });
  // 分割线替换：---、***、___ 单独一行替换为 <hr>
  html = html.replace(/<br>(-{3,}|\*{3,}|_{3,})(<br>|$)/g, '<hr>$2');
  // 链接替换：[text](url) → <a href="url">text</a>
  html = html.replace(/\\[([^\\]]+)\\]\\(([^)]+)\\)/g, '<a href="$2">$1</a>');
  // 删除线替换：~~text~~ → <del>text</del>（先于加粗/斜体，避免 ~~ 被误处理）
  html = html.replace(/~~(.+?)~~/g, '<del>$1</del>');
  // 加粗替换：**text** → <strong>text</strong>（先于斜体，避免 ** 被误匹配为两个 *）
  html = html.replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>');
  // 斜体替换：*text* → <em>text</em>（只支持 * 语法，不支持 _ 语法避免与变量名冲突）
  html = html.replace(/\*(.+?)\*/g, '<em>$1</em>');
  // 恢复代码块
  html = html.replace(/\\u0001(\\d+)\\u0001/g, (_, idx) => blocks[parseInt(idx)] || '');
  return html;
}

function isNearBottom() {
  const messages = document.getElementById('messages');
  if (!messages) return true;
  return messages.scrollHeight - messages.scrollTop - messages.clientHeight < 50;
}

function addMsg(role, text, extra) {
  const el = document.createElement('div');
  el.className = 'msg ' + role;
  el.innerHTML = role==='asst' ? renderMD(text) : escapeHtml(text);
  if(extra) { const b=document.createElement('span');b.style.cssText='font-size:10px;opacity:0.6;margin-left:4px';b.textContent=extra;el.prepend(b); }
  // 复制按钮：hover 时显示，点击复制原始文本
  const copyBtn = document.createElement('button');
  copyBtn.className = 'copy-btn';
  copyBtn.textContent = '复制';
  copyBtn.onclick = () => {
    navigator.clipboard.writeText(text).then(() => {
      copyBtn.textContent = '已复制';
      setTimeout(() => { copyBtn.textContent = '复制'; }, 1500);
    }).catch(() => {
      copyBtn.textContent = '复制失败';
      setTimeout(() => { copyBtn.textContent = '复制'; }, 1500);
    });
  };
  el.appendChild(copyBtn);
  // 代码块复制按钮：为每个 <pre> 添加复制按钮
  el.querySelectorAll('pre').forEach(pre => {
    const btn = document.createElement('button');
    btn.className = 'code-copy-btn';
    btn.textContent = '复制';
    btn.onclick = () => {
      const code = pre.querySelector('code');
      const codeText = code ? code.textContent : pre.textContent;
      navigator.clipboard.writeText(codeText).then(() => {
        btn.textContent = '已复制';
        setTimeout(() => { btn.textContent = '复制'; }, 1500);
      }).catch(() => {
        btn.textContent = '复制失败';
        setTimeout(() => { btn.textContent = '复制'; }, 1500);
      });
    };
    pre.appendChild(btn);
  });
  const shouldScroll = isNearBottom();
  document.getElementById('messages').appendChild(el);
  if(shouldScroll) el.scrollIntoView({behavior:'smooth'});
  // 持久化消息（流式占位消息 '...' 也会被保存，done 事件时会更新为最终内容）
  messages.push({ role, text, extra });
  saveMessages();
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
  if(streamingEl) {
    streamingEl.innerHTML = renderMD(streamBuf) || '(stopped)';
    // 更新持久化消息中最后一条 asst 消息的文本
    for(let i = messages.length - 1; i >= 0; i--) {
      if(messages[i].role === 'asst') { messages[i].text = streamBuf || '(stopped)'; break; }
    }
    saveMessages();
    // 同步到 extension 端 workspaceState（跨会话持久化）
    vscode.postMessage({type:'saveHistory', messages: messages.slice(-200)});
  }
  streamingEl = null;
  document.getElementById('btnSend').style.display='';
  document.getElementById('btnAbort').style.display='none';
}

function newSession() { vscode.postMessage({type:'newSession'}); }

// 清空当前对话和持久化状态
function clearMessages() {
  messages = [];
  saveMessages();
  document.getElementById('messages').innerHTML = '';
  streamingEl = null;
  streamBuf = '';
  // 同步清空 extension 端 workspaceState
  vscode.postMessage({type:'saveHistory', messages: []});
}

window.addEventListener('message', e => {
  const msg = e.data;
  if(msg.type === 'event') {
    switch(msg.event) {
      case 'delta': case 'content_delta': {
        const t = typeof msg.data==='string' ? msg.data : (msg.data?.text||msg.data?.delta||'');
        streamBuf += t;
        if(streamingEl) { streamingEl.innerHTML = renderMD(streamBuf)+'<span class="cursor"></span>'; if(isNearBottom()) streamingEl.scrollIntoView({behavior:'smooth'}); }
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
        if(streamingEl) {
          streamingEl.innerHTML=renderMD(streamBuf);
          streamingEl=null;
          // 更新持久化消息中最后一条 asst 消息的文本为最终流式内容
          for(let i = messages.length - 1; i >= 0; i--) {
            if(messages[i].role === 'asst') { messages[i].text = streamBuf; break; }
          }
          saveMessages();
          // 同步到 extension 端 workspaceState（跨会话持久化）
          vscode.postMessage({type:'saveHistory', messages: messages.slice(-200)});
        }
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
  } else if(msg.type === 'system') {
    addMsg('tool', msg.text, '系统');
  } else if(msg.type === 'send') {
    document.getElementById('input').value = msg.text; send();
  } else if(msg.type === 'sessions') {
    const el = document.getElementById('sessions');
    el.style.display='block';
    el.innerHTML = (msg.data||[]).map(s => '<button onclick="vscode.postMessage({type:\'send\',text:\'restore session '+escapeAttr(s.id)+'\'})">'+escapeHtml(s.title||'Untitled')+' ('+s.message_count+')</button>').join('');
  } else if(msg.type === 'permissionResolved') {
    const el = document.getElementById('perm-'+msg.permissionId);
    if(el) el.remove();
  } else if(msg.type === 'historyLoaded') {
    // 从 extension 端 workspaceState 恢复跨会话消息（仅当本地无历史时）
    if (messages.length === 0 && Array.isArray(msg.data) && msg.data.length > 0) {
      messages = msg.data;
      saveMessages();
      msg.data.forEach(m => {
        if (m.role === 'streaming') return;
        const el = document.createElement('div');
        el.className = 'msg ' + m.role;
        el.innerHTML = m.role === 'asst' ? renderMD(m.text) : escapeHtml(m.text);
        if (m.extra) { const b = document.createElement('span'); b.style.cssText='font-size:10px;opacity:0.6;margin-left:4px'; b.textContent = m.extra; el.prepend(b); }
        const copyBtn = document.createElement('button');
        copyBtn.className = 'copy-btn';
        copyBtn.textContent = '复制';
        copyBtn.onclick = () => {
          navigator.clipboard.writeText(m.text).then(() => {
            copyBtn.textContent = '已复制';
            setTimeout(() => { copyBtn.textContent = '复制'; }, 1500);
          }).catch(() => {
            copyBtn.textContent = '复制失败';
            setTimeout(() => { copyBtn.textContent = '复制'; }, 1500);
          });
        };
        el.appendChild(copyBtn);
        el.querySelectorAll('pre').forEach(pre => {
          const btn = document.createElement('button');
          btn.className = 'code-copy-btn';
          btn.textContent = '复制';
          btn.onclick = () => {
            const code = pre.querySelector('code');
            const codeText = code ? code.textContent : pre.textContent;
            navigator.clipboard.writeText(codeText).then(() => {
              btn.textContent = '已复制';
              setTimeout(() => { btn.textContent = '复制'; }, 1500);
            }).catch(() => {
              btn.textContent = '复制失败';
              setTimeout(() => { btn.textContent = '复制'; }, 1500);
            });
          };
          pre.appendChild(btn);
        });
        document.getElementById('messages').appendChild(el);
      });
    }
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

// webview 加载时恢复历史消息
loadMessages();
// 请求 extension 端从 workspaceState 加载跨会话持久化的消息
vscode.postMessage({type:'loadHistory'});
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
