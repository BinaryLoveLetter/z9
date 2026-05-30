import * as vscode from 'vscode';
import { ChatPanelProvider } from './chatProvider';
import { InlineCompletionProvider } from './inlineCompletion';
import { DiffHandler } from './diffHandler';
import { apiClient } from './apiClient';

// Register alaric-review scheme for diff viewing
class ReviewDiffProvider implements vscode.TextDocumentContentProvider {
  provideTextDocumentContent(uri: vscode.Uri): string {
    // Content will be loaded from API
    return 'Loading diff...';
  }
}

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

  // Check connection
  apiClient.ping().then((ok) => {
    if (ok) {
      statusBar.text = '$(hubot) Alaric';
      statusBar.tooltip = 'Alaric — Connected';
    } else {
      statusBar.text = '$(circle-slash) Alaric';
      statusBar.tooltip = 'Alaric — Not connected. Run `alaric --web` to start.';
    }
  });

  // Chat panel
  const chatProvider = new ChatPanelProvider(context.extensionUri);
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
    vscode.commands.registerCommand('alaric.fixCode', async () => {
      const editor = vscode.window.activeTextEditor;
      if (!editor) return;
      const selection = editor.document.getText(editor.selection);
      const diagnostics = vscode.languages.getDiagnostics(editor.document.uri);
      const errors = diagnostics
        .filter((d) => d.severity === vscode.DiagnosticSeverity.Error)
        .map((d) => `- Line ${d.range.start.line + 1}: ${d.message}`)
        .join('\n');
      const prompt = `Fix the following code issues:\n\nFile: ${editor.document.fileName}\n\n\`\`\`\n${selection}\n\`\`\`\n\nErrors:\n${errors || 'none'}`;
      chatProvider.sendMessage(prompt);
    })
  );

  context.subscriptions.push(
    vscode.commands.registerCommand('alaric.explainCode', async () => {
      const editor = vscode.window.activeTextEditor;
      if (!editor) return;
      const selection = editor.document.getText(editor.selection) || editor.document.getText();
      const prompt = `Explain the following code:\n\n\`\`\`\n${selection}\n\`\`\``;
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
  const diffHandler = new DiffHandler();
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

      // Find or create Alaric terminal
      let terminal = vscode.window.terminals.find((t) => t.name === 'Alaric');
      if (!terminal) {
        terminal = vscode.window.createTerminal('Alaric');
      }

      // Escape prompt for shell
      const escapedPrompt = prompt.replace(/"/g, '\\"');
      terminal.sendText(`alaric --run "${escapedPrompt}"`);
      terminal.show();
    })
  );

  context.subscriptions.push(
    vscode.commands.registerCommand('alaric.openTerminal', () => {
      let terminal = vscode.window.terminals.find((t) => t.name === 'Alaric');
      if (!terminal) {
        terminal = vscode.window.createTerminal('Alaric');
      }
      terminal.show();
    })
  );

  context.subscriptions.push(
    vscode.commands.registerCommand('alaric.explainInTerminal', async () => {
      const editor = vscode.window.activeTextEditor;
      if (!editor) return;
      const selection = editor.document.getText(editor.selection) || editor.document.getText();
      const escapedSelection = selection.replace(/"/g, '\\"').replace(/\n/g, '\\n');

      let terminal = vscode.window.terminals.find((t) => t.name === 'Alaric');
      if (!terminal) {
        terminal = vscode.window.createTerminal('Alaric');
      }

      terminal.sendText(`alaric --run "explain the following code: ${escapedSelection}"`);
      terminal.show();
    })
  );

  context.subscriptions.push(
    vscode.commands.registerCommand('alaric.fixInTerminal', async () => {
      const editor = vscode.window.activeTextEditor;
      if (!editor) return;
      const selection = editor.document.getText(editor.selection);
      const diagnostics = vscode.languages.getDiagnostics(editor.document.uri);
      const errors = diagnostics
        .filter((d) => d.severity === vscode.DiagnosticSeverity.Error)
        .map((d) => `Line ${d.range.start.line + 1}: ${d.message}`)
        .join('; ');
      const escapedSelection = selection.replace(/"/g, '\\"').replace(/\n/g, '\\n');
      const escapedErrors = errors.replace(/"/g, '\\"');

      let terminal = vscode.window.terminals.find((t) => t.name === 'Alaric');
      if (!terminal) {
        terminal = vscode.window.createTerminal('Alaric');
      }

      terminal.sendText(`alaric --run "fix the following code issues: ${escapedSelection}. Errors: ${escapedErrors}"`);
      terminal.show();
    })
  );
}

export function deactivate() {}
