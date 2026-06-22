import * as vscode from 'vscode';

export class DiffHandler {
  private _originalUri: vscode.Uri | null = null;
  private _modifiedUri: vscode.Uri | null = null;
  private _targetEditor: vscode.TextEditor | null = null;
  private _onAccepted?: (editor: vscode.TextEditor) => void;

  // 注册接受变更后的回调，用于触发验证等后续操作
  onAccepted(callback: (editor: vscode.TextEditor) => void) {
    this._onAccepted = callback;
  }

  async showDiff(original: string, modified: string, language: string) {
    this._targetEditor = vscode.window.activeTextEditor || null;

    const origDoc = await vscode.workspace.openTextDocument({ content: original, language });
    const modDoc = await vscode.workspace.openTextDocument({ content: modified, language });
    this._originalUri = origDoc.uri;
    this._modifiedUri = modDoc.uri;
    await vscode.commands.executeCommand('vscode.diff',
      this._originalUri,
      this._modifiedUri,
      'Alaric: Suggested Changes (Left: Original, Right: Modified)'
    );
  }

  async accept() {
    if (!this._targetEditor || !this._modifiedUri) return;

    // 检查当前活动编辑器是否是 diff editor 的 modified 侧
    // 避免用户切换编辑器后 closeActiveEditor 关闭错误的编辑器
    const activeEditor = vscode.window.activeTextEditor;
    if (!activeEditor || activeEditor.document.uri.toString() !== this._modifiedUri.toString()) {
      vscode.window.showWarningMessage('diff editor 已关闭或不在前台，请重新发起 review');
      this._cleanup();
      return;
    }

    try {
      const modDoc = await vscode.workspace.openTextDocument(this._modifiedUri);
      const content = modDoc.getText();
      const fullRange = new vscode.Range(
        this._targetEditor.document.positionAt(0),
        this._targetEditor.document.positionAt(this._targetEditor.document.getText().length)
      );
      await this._targetEditor.edit((edit) => edit.replace(fullRange, content));
      await vscode.commands.executeCommand('workbench.action.closeActiveEditor');
      // 接受变更后触发回调，用于运行验证命令等后续操作
      if (this._onAccepted) {
        const editor = this._targetEditor;
        // 延迟一帧确保编辑器焦点已切换回 targetEditor
        setTimeout(() => this._onAccepted?.(editor), 100);
      }
    } catch (err) {
      vscode.window.showErrorMessage(`Failed to apply changes: ${err}`);
    } finally {
      this._cleanup();
    }
  }

  async reject() {
    if (!this._modifiedUri) return;

    // 只在当前活动编辑器是 diff editor 时关闭，避免关闭错误的编辑器
    const activeEditor = vscode.window.activeTextEditor;
    if (activeEditor && activeEditor.document.uri.toString() === this._modifiedUri.toString()) {
      await vscode.commands.executeCommand('workbench.action.closeActiveEditor');
    } else {
      vscode.window.showWarningMessage('diff editor 已关闭或不在前台，请重新发起 review');
    }
    this._cleanup();
  }

  private _cleanup() {
    this._originalUri = null;
    this._modifiedUri = null;
    this._targetEditor = null;
  }
}
