import * as vscode from 'vscode';

export class DiffHandler {
  private _originalUri: vscode.Uri | null = null;
  private _modifiedUri: vscode.Uri | null = null;
  private _targetEditor: vscode.TextEditor | null = null;

  async showDiff(original: string, modified: string, language: string) {
    const ext = language === 'typescript' ? '.ts' : language === 'javascript' ? '.js' : '.txt';
    this._originalUri = vscode.Uri.parse(`untitled:original${ext}`);
    this._modifiedUri = vscode.Uri.parse(`untitled:modified${ext}`);

    const origDoc = await vscode.workspace.openTextDocument(this._originalUri);
    const modDoc = await vscode.workspace.openTextDocument(this._modifiedUri);
    const origEditor = await vscode.window.showTextDocument(origDoc);
    await origEditor.edit((edit) => edit.insert(new vscode.Position(0, 0), original));

    this._targetEditor = vscode.window.activeTextEditor || null;
    await vscode.commands.executeCommand('vscode.diff',
      this._originalUri,
      this._modifiedUri,
      'Alaric: Suggested Changes (Left: Original, Right: Modified)'
    );
  }

  async accept() {
    if (!this._targetEditor || !this._modifiedUri) return;
    const modDoc = await vscode.workspace.openTextDocument(this._modifiedUri);
    const content = modDoc.getText();
    const fullRange = new vscode.Range(
      this._targetEditor.document.positionAt(0),
      this._targetEditor.document.positionAt(this._targetEditor.document.getText().length)
    );
    await this._targetEditor.edit((edit) => edit.replace(fullRange, content));
    await vscode.commands.executeCommand('workbench.action.closeActiveEditor');
    this._cleanup();
  }

  async reject() {
    await vscode.commands.executeCommand('workbench.action.closeActiveEditor');
    this._cleanup();
  }

  private _cleanup() {
    this._originalUri = null;
    this._modifiedUri = null;
    this._targetEditor = null;
  }
}
