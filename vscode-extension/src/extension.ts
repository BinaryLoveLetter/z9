import * as vscode from 'vscode';
import { ChatPanelProvider } from './chatProvider';
import { InlineCompletionProvider } from './inlineCompletion';
import { DiffHandler } from './diffHandler';
import { apiClient } from './apiClient';
import {
  buildEditorContext,
  buildExplainPrompt,
  buildFixPrompt,
  shellQuoteForTerminal,
} from './contextBuilder';

export function activate(context: vscode.ExtensionContext) {
  const config = vscode.workspace.getConfiguration('alaric');
  const apiUrl = config.get<string>('apiUrl') || 'http://127.0.0.1:9876';
  apiClient.setBaseUrl(apiUrl);

  // Status bar — shows connection state
  const statusBar = vscode.window.createStatusBarItem(vscode.StatusBarAlignment.Left, 100);
  statusBar.text = '$(hubot) Alaric';
  statusBar.tooltip = 'Alaric — Checking connection...';
  statusBar.command = 'alaric.openChat';
  statusBar.show();
  context.subscriptions.push(statusBar);

  // 工作流状态栏 — 显示当前工作流阶段（修复中/验证中等）
  const workflowBarItem = vscode.window.createStatusBarItem(vscode.StatusBarAlignment.Left, 90);
  workflowBarItem.tooltip = 'Alaric 工作流状态';
  context.subscriptions.push(workflowBarItem);
  let workflowResetTimer: ReturnType<typeof setTimeout> | undefined;
  const setWorkflowStatus = (status: string, icon: string) => {
    workflowBarItem.text = `$(${icon}) ${status}`;
    workflowBarItem.tooltip = `Alaric 工作流：${status}`;
    workflowBarItem.show();
    if (workflowResetTimer) clearTimeout(workflowResetTimer);
    // 30 秒后自动恢复为就绪状态
    workflowResetTimer = setTimeout(() => {
      workflowBarItem.hide();
    }, 30_000);
  };

  // 状态栏刷新频率自适应：有运行中任务时 5 秒刷新，无任务时 30 秒刷新
  let statusTimer: ReturnType<typeof setInterval> | undefined;
  let currentInterval = 30_000;
  const scheduleStatusRefresh = (interval: number) => {
    if (statusTimer) clearInterval(statusTimer);
    currentInterval = interval;
    statusTimer = setInterval(refreshStatus, interval);
  };

  const refreshStatus = async () => {
    const result = await apiClient.pingWithStatus();
    if (result.ok) {
      const sessions = await apiClient.listSessions().catch(() => []);
      const recentSession = sessions[0];
      // 检查最近 session 是否有运行中的 thread
      let runningCount = 0;
      if (recentSession) {
        const threads = await apiClient.listAgentThreads(recentSession.id).catch(() => []);
        runningCount = threads.filter(
          (t) => t.status === 'running' || t.status === 'pending'
        ).length;
      }
      // 有运行中任务时显示 spinning 图标
      statusBar.text = runningCount > 0 ? '$(sync~spin) Alaric' : '$(hubot) Alaric';
      const sessionText = recentSession ? `\n最近 Session: ${recentSession.title} (${recentSession.message_count})` : '';
      const taskText = runningCount > 0 ? `\n运行中任务: ${runningCount}` : '';
      statusBar.tooltip = `Alaric — Connected\nAPI: ${apiUrl}${sessionText}${taskText}`;
      // 根据运行状态自适应调整刷新间隔
      const newInterval = runningCount > 0 ? 5_000 : 30_000;
      if (newInterval !== currentInterval) {
        scheduleStatusRefresh(newInterval);
      }
    } else {
      statusBar.text = '$(circle-slash) Alaric';
      let errorDetail: string;
      if (result.error === 'timeout') {
        errorDetail = '连接超时（5s），服务可能无响应';
      } else if (result.error === 'http') {
        errorDetail = `HTTP ${result.statusCode}，服务返回错误`;
      } else {
        errorDetail = '无法连接，请确认已运行 `alaric --web`';
      }
      statusBar.tooltip = `Alaric — Not connected\nAPI: ${apiUrl}\n${errorDetail}`;
      // 连接失败时恢复 30 秒刷新
      if (currentInterval !== 30_000) {
        scheduleStatusRefresh(30_000);
      }
    }
  };

  refreshStatus();
  scheduleStatusRefresh(30_000);
  context.subscriptions.push({ dispose: () => { if (statusTimer) clearInterval(statusTimer); } });

  const diffHandler = new DiffHandler();

  // Chat panel
  const chatProvider = new ChatPanelProvider(context.extensionUri, diffHandler, context);
  context.subscriptions.push(
    vscode.window.registerWebviewViewProvider('alaric.chatView', chatProvider)
  );

  // 接受 diff 变更后自动运行验证命令，形成"修复 -> diff -> 接受 -> 验证"闭环
  diffHandler.onAccepted((editor) => {
    const ctx = buildEditorContext(editor);
    const command = ctx.validationCommands[0];
    if (command) {
      setWorkflowStatus('验证中', 'check');
      const terminal = getOrCreateAlaricTerminal();
      terminal.sendText(command);
      terminal.show();
      chatProvider.addSystemMessage(`✓ 变更已接受，正在运行验证：${command}`);
    } else {
      chatProvider.addSystemMessage('✓ 变更已接受（当前文件类型无建议验证命令）');
    }
  });

  // Commands
  context.subscriptions.push(
    vscode.commands.registerCommand('alaric.openChat', () => {
      vscode.commands.executeCommand('alaric.chatView.focus');
    })
  );

  context.subscriptions.push(
    vscode.commands.registerCommand('alaric.refreshStatus', refreshStatus)
  );

  context.subscriptions.push(
    vscode.commands.registerCommand('alaric.fixCode', async () => {
      const editor = vscode.window.activeTextEditor;
      if (!editor) return;
      setWorkflowStatus('修复中', 'tools');
      const recentFailure = await apiClient.getRecentFailedValidation();
      const prompt = buildFixPrompt(buildEditorContext(editor), recentFailure);
      chatProvider.sendMessage(prompt);
    })
  );

  context.subscriptions.push(
    vscode.commands.registerCommand('alaric.explainCode', async () => {
      const editor = vscode.window.activeTextEditor;
      if (!editor) return;
      const recentFailure = await apiClient.getRecentFailedValidation();
      const prompt = buildExplainPrompt(buildEditorContext(editor), recentFailure);
      chatProvider.sendMessage(prompt);
    })
  );

  // Inline completions
  const completionProvider = new InlineCompletionProvider(apiUrl);
  context.subscriptions.push(
    vscode.languages.registerInlineCompletionItemProvider(
      { pattern: '**' },
      completionProvider
    )
  );

  // Diff commands
  context.subscriptions.push(
    vscode.commands.registerCommand('alaric.acceptDiff', () => diffHandler.accept()),
    vscode.commands.registerCommand('alaric.rejectDiff', () => diffHandler.reject())
  );

  // Review commands — 使用 QuickPick 从 session/thread/file 列表选择，替代手动输入
  context.subscriptions.push(
    vscode.commands.registerCommand('alaric.reviewDiff', async () => {
      const sessionId = await pickSession();
      if (!sessionId) return;
      const threadId = await pickThread(sessionId);
      if (!threadId) return;
      const file = await pickFile(sessionId, threadId);
      if (!file) return;
      chatProvider.showReviewDiff(sessionId, threadId, file);
    })
  );

  context.subscriptions.push(
    vscode.commands.registerCommand('alaric.applyReview', async () => {
      const sessionId = await pickSession();
      if (!sessionId) return;
      const threadId = await pickThread(sessionId);
      if (!threadId) return;
      chatProvider.applyReview(sessionId, threadId);
    })
  );

  context.subscriptions.push(
    vscode.commands.registerCommand('alaric.discardReview', async () => {
      const sessionId = await pickSession();
      if (!sessionId) return;
      const threadId = await pickThread(sessionId);
      if (!threadId) return;
      chatProvider.discardReview(sessionId, threadId);
    })
  );

  // Terminal commands
  context.subscriptions.push(
    vscode.commands.registerCommand('alaric.runInTerminal', async () => {
      const prompt = await vscode.window.showInputBox({
        prompt: 'Enter prompt for Alaric',
        placeHolder: 'e.g., explain this codebase, fix this bug, write tests for...',
      });
      if (!prompt) return;

      const terminal = getOrCreateAlaricTerminal();
      terminal.sendText(`alaric --run ${shellQuoteForTerminal(prompt)}`);
      terminal.show();
    })
  );

  context.subscriptions.push(
    vscode.commands.registerCommand('alaric.openTerminal', () => {
      const terminal = getOrCreateAlaricTerminal();
      terminal.show();
    })
  );

  context.subscriptions.push(
    vscode.commands.registerCommand('alaric.runSuggestedValidation', () => {
      const editor = vscode.window.activeTextEditor;
      if (!editor) return;
      const contextForEditor = buildEditorContext(editor);
      const command = contextForEditor.validationCommands[0];
      if (!command) {
        vscode.window.showWarningMessage('No suggested validation command for current file');
        return;
      }
      const terminal = getOrCreateAlaricTerminal();
      terminal.sendText(command);
      terminal.show();
    })
  );

  context.subscriptions.push(
    vscode.commands.registerCommand('alaric.explainInTerminal', async () => {
      const editor = vscode.window.activeTextEditor;
      if (!editor) return;
      const recentFailure = await apiClient.getRecentFailedValidation();
      const prompt = buildExplainPrompt(buildEditorContext(editor), recentFailure);
      const terminal = getOrCreateAlaricTerminal();
      terminal.sendText(`alaric --run ${shellQuoteForTerminal(prompt)}`);
      terminal.show();
    })
  );

  context.subscriptions.push(
    vscode.commands.registerCommand('alaric.fixInTerminal', async () => {
      const editor = vscode.window.activeTextEditor;
      if (!editor) return;
      const recentFailure = await apiClient.getRecentFailedValidation();
      const prompt = buildFixPrompt(buildEditorContext(editor), recentFailure);
      const terminal = getOrCreateAlaricTerminal();
      terminal.sendText(`alaric --run ${shellQuoteForTerminal(prompt)}`);
      terminal.show();
    })
  );
}

export function deactivate() {}

function getOrCreateAlaricTerminal(): vscode.Terminal {
  const existing = vscode.window.terminals.find((terminal) => terminal.name === 'Alaric');
  return existing || vscode.window.createTerminal('Alaric');
}

// QuickPick helpers — 从后端 API 获取列表，让用户选择而非手动输入

interface QuickPickItem {
  label: string;
  description?: string;
  detail: string;
}

async function pickSession(): Promise<string | undefined> {
  const sessions = await apiClient.listSessions();
  if (sessions.length === 0) {
    vscode.window.showWarningMessage('No sessions available');
    return undefined;
  }
  const items: QuickPickItem[] = sessions.map((s) => ({
    label: s.title || s.id,
    description: `${s.message_count} messages`,
    detail: s.id,
  }));
  const picked = await vscode.window.showQuickPick(items, {
    placeHolder: 'Select a session',
  });
  return picked?.detail;
}

async function pickThread(sessionId: string): Promise<string | undefined> {
  const threads = await apiClient.listAgentThreads(sessionId);
  if (threads.length === 0) {
    vscode.window.showWarningMessage('No threads available for this session');
    return undefined;
  }
  const items: QuickPickItem[] = threads.map((t) => ({
    label: t.agent_name || t.thread_id,
    description: t.status,
    detail: t.thread_id,
  }));
  const picked = await vscode.window.showQuickPick(items, {
    placeHolder: 'Select a thread',
  });
  return picked?.detail;
}

async function pickFile(sessionId: string, threadId: string): Promise<string | undefined> {
  const artifacts = await apiClient.getArtifacts(sessionId, threadId);
  const fileSet = new Set<string>();
  for (const art of artifacts) {
    for (const f of art.diff_files || []) {
      fileSet.add(f);
    }
  }
  const files = Array.from(fileSet);
  if (files.length === 0) {
    vscode.window.showWarningMessage('No changed files available for this thread');
    return undefined;
  }
  const picked = await vscode.window.showQuickPick(files, {
    placeHolder: 'Select a file to review',
  });
  return picked;
}
