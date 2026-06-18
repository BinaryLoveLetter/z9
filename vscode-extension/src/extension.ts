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

  const refreshStatus = async () => {
    const ok = await apiClient.ping();
    if (ok) {
      statusBar.text = '$(hubot) Alaric';
      const sessions = await apiClient.listSessions().catch(() => []);
      const recentSession = sessions[0];
      const sessionText = recentSession ? `\n最近 Session: ${recentSession.title} (${recentSession.message_count})` : '';
      statusBar.tooltip = `Alaric — Connected\nAPI: ${apiUrl}${sessionText}`;
    } else {
      statusBar.text = '$(circle-slash) Alaric';
      statusBar.tooltip = `Alaric — Not connected\nAPI: ${apiUrl}\nRun \`alaric --web\` to start.`;
    }
  };

  refreshStatus();
  const statusTimer = setInterval(refreshStatus, 30_000);
  context.subscriptions.push({ dispose: () => clearInterval(statusTimer) });

  const diffHandler = new DiffHandler();

  // Chat panel
  const chatProvider = new ChatPanelProvider(context.extensionUri, diffHandler);
  context.subscriptions.push(
    vscode.window.registerWebviewViewProvider('alaric.chatView', chatProvider)
  );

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

  // Review commands
  context.subscriptions.push(
    vscode.commands.registerCommand('alaric.reviewDiff', async () => {
      const sessionId = await vscode.window.showInputBox({ prompt: 'Session ID' });
      const threadId = await vscode.window.showInputBox({ prompt: 'Thread ID' });
      const file = await vscode.window.showInputBox({ prompt: 'File path' });
      if (sessionId && threadId && file) {
        chatProvider.showReviewDiff(sessionId, threadId, file);
      }
    })
  );

  context.subscriptions.push(
    vscode.commands.registerCommand('alaric.applyReview', async () => {
      const sessionId = await vscode.window.showInputBox({ prompt: 'Session ID' });
      const threadId = await vscode.window.showInputBox({ prompt: 'Thread ID' });
      if (sessionId && threadId) {
        chatProvider.applyReview(sessionId, threadId);
      }
    })
  );

  context.subscriptions.push(
    vscode.commands.registerCommand('alaric.discardReview', async () => {
      const sessionId = await vscode.window.showInputBox({ prompt: 'Session ID' });
      const threadId = await vscode.window.showInputBox({ prompt: 'Thread ID' });
      if (sessionId && threadId) {
        chatProvider.discardReview(sessionId, threadId);
      }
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
