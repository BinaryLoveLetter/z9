import * as vscode from 'vscode';
import { ChatPanelProvider } from './chatProvider';
import { InlineCompletionProvider } from './inlineCompletion';
import { DiffHandler } from './diffHandler';

const Z9_URL = 'http://127.0.0.1:9876';

export function activate(context: vscode.ExtensionContext) {
  // Chat panel
  const chatProvider = new ChatPanelProvider(context.extensionUri, Z9_URL);
  context.subscriptions.push(
    vscode.window.registerWebviewViewProvider('z9.chatView', chatProvider)
  );

  // Commands
  context.subscriptions.push(
    vscode.commands.registerCommand('z9.openChat', () => {
      vscode.commands.executeCommand('z9.chatView.focus');
    })
  );

  context.subscriptions.push(
    vscode.commands.registerCommand('z9.fixCode', async () => {
      const editor = vscode.window.activeTextEditor;
      if (!editor) return;
      const selection = editor.document.getText(editor.selection);
      const diagnostics = vscode.languages.getDiagnostics(editor.document.uri);
      const errors = diagnostics
        .filter((d) => d.severity === vscode.DiagnosticSeverity.Error)
        .map((d) => d.message)
        .join('\n');
      const prompt = `Fix the following code issues:\n\nCode:\n\`\`\`\n${selection}\n\`\`\`\n\nErrors:\n${errors}`;
      chatProvider.sendMessage(prompt);
    })
  );

  context.subscriptions.push(
    vscode.commands.registerCommand('z9.explainCode', async () => {
      const editor = vscode.window.activeTextEditor;
      if (!editor) return;
      const selection = editor.document.getText(editor.selection);
      const prompt = `Explain the following code:\n\n\`\`\`\n${selection}\n\`\`\``;
      chatProvider.sendMessage(prompt);
    })
  );

  // Inline completions
  const completionProvider = new InlineCompletionProvider(Z9_URL);
  context.subscriptions.push(
    vscode.languages.registerInlineCompletionItemProvider(
      { pattern: '**' },
      completionProvider
    )
  );

  // Diff handler
  const diffHandler = new DiffHandler();
  context.subscriptions.push(
    vscode.commands.registerCommand('z9.acceptDiff', () => diffHandler.accept()),
    vscode.commands.registerCommand('z9.rejectDiff', () => diffHandler.reject())
  );

  // Status bar
  const statusBar = vscode.window.createStatusBarItem(vscode.StatusBarAlignment.Left, 100);
  statusBar.text = '$(hubot) Z9';
  statusBar.tooltip = 'Z9 AI Coding Agent — Connected';
  statusBar.command = 'z9.openChat';
  statusBar.show();
  context.subscriptions.push(statusBar);
}

export function deactivate() {}
