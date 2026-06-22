import * as vscode from 'vscode';

export interface RecentFailedValidation {
  sessionId?: string;
  runId?: string;
  command?: string;
  summary?: string;
  status?: string;
}

export interface EditorContext {
  absolutePath: string;
  relativePath: string;
  languageId: string;
  selectionRange: string;
  hasSelection: boolean;
  code: string;
  diagnostics: string[];
  validationCommands: string[];
}

const MAX_DIAGNOSTICS = 12;

export function buildEditorContext(editor: vscode.TextEditor): EditorContext {
  const document = editor.document;
  const selection = editor.selection;
  const hasSelection = !selection.isEmpty;
  const selectedText = hasSelection ? document.getText(selection) : '';
  const activeLine = document.lineAt(selection.active.line).text;
  const code = selectedText || activeLine || document.getText();
  const diagnostics = vscode.languages
    .getDiagnostics(document.uri)
    .filter((diagnostic) => !hasSelection || diagnostic.range.intersection(selection) !== undefined)
    .sort((left, right) => left.range.start.line - right.range.start.line || left.range.start.character - right.range.start.character)
    .slice(0, MAX_DIAGNOSTICS)
    .map(formatDiagnostic);

  return {
    absolutePath: document.uri.fsPath || document.fileName,
    relativePath: workspaceRelativePath(document),
    languageId: document.languageId,
    selectionRange: formatRange(hasSelection ? selection : document.lineAt(selection.active.line).range),
    hasSelection,
    code,
    diagnostics,
    validationCommands: inferValidationCommands(document),
  };
}

export function buildFixPrompt(context: EditorContext, recentFailure?: RecentFailedValidation | null): string {
  return [
    '请修复当前 VS Code 文件中的代码问题。',
    '',
    '约束：',
    '- 先基于真实文件路径、选区范围、诊断信息和最近失败验证判断问题，不要臆想不存在的接口。',
    '- 优先给出最小可验证改动；如果需要改多个文件，请说明原因。',
    '- 输出可执行的修改建议，并列出建议运行的最小验证命令。',
    '',
    renderContext(context, recentFailure),
  ].join('\n');
}

export function buildExplainPrompt(context: EditorContext, recentFailure?: RecentFailedValidation | null): string {
  return [
    '请解释当前 VS Code 上下文中的代码。',
    '',
    '要求：',
    '- 结合文件路径、语言、选区范围和诊断信息说明代码职责。',
    '- 如果诊断或最近验证失败与这段代码相关，请指出可能原因。',
    '- 只基于给出的上下文和项目内可验证事实，不要臆想业务。',
    '',
    renderContext(context, recentFailure),
  ].join('\n');
}

export function shellQuoteForTerminal(value: string): string {
  // PowerShell 转义规则：反引号 ` 是转义字符，双引号字符串内需要转义 " ` $
  // 转义顺序：先转义反引号本身（``），再用反引号转义双引号（`"）和美元符号（`$）
  const escaped = value
    .replace(/\r?\n/g, '\\n')
    .replace(/`/g, '``')
    .replace(/"/g, '`"')
    .replace(/\$/g, '`$');
  return `"${escaped}"`;
}

function renderContext(context: EditorContext, recentFailure?: RecentFailedValidation | null): string {
  const diagnostics = context.diagnostics.length > 0 ? context.diagnostics.join('\n') : '- 当前选区/行没有 VS Code 诊断。';
  const validationCommands = context.validationCommands.length > 0
    ? context.validationCommands.map((command) => `- ${command}`).join('\n')
    : '- 运行项目中最小相关验证。';
  const recentFailureText = recentFailure ? formatRecentFailure(recentFailure) : '- 未读取到最近失败验证。';

  return [
    '上下文：',
    `- 文件：${context.relativePath}`,
    `- 绝对路径：${context.absolutePath}`,
    `- 语言：${context.languageId}`,
    `- 范围：${context.selectionRange}${context.hasSelection ? '' : '（未选择代码，使用当前行）'}`,
    '',
    'VS Code 诊断：',
    diagnostics,
    '',
    '最近失败验证：',
    recentFailureText,
    '',
    '建议最小验证：',
    validationCommands,
    '',
    '代码：',
    `\`\`\`${context.languageId}`,
    context.code,
    '```',
  ].join('\n');
}

function formatDiagnostic(diagnostic: vscode.Diagnostic): string {
  const severity = diagnosticSeverityLabel(diagnostic.severity);
  const source = diagnostic.source ? ` (${diagnostic.source})` : '';
  const codeValue = typeof diagnostic.code === 'object' ? diagnostic.code.value : diagnostic.code;
  const code = codeValue ? ` [${codeValue}]` : '';
  return `- ${severity} ${formatRange(diagnostic.range)}${source}${code}: ${diagnostic.message}`;
}

function diagnosticSeverityLabel(severity: vscode.DiagnosticSeverity): string {
  switch (severity) {
    case vscode.DiagnosticSeverity.Error:
      return 'error';
    case vscode.DiagnosticSeverity.Warning:
      return 'warning';
    case vscode.DiagnosticSeverity.Information:
      return 'info';
    case vscode.DiagnosticSeverity.Hint:
      return 'hint';
    default:
      return 'unknown';
  }
}

function formatRange(range: vscode.Range): string {
  const startLine = range.start.line + 1;
  const startCharacter = range.start.character + 1;
  const endLine = range.end.line + 1;
  const endCharacter = range.end.character + 1;
  return `${startLine}:${startCharacter}-${endLine}:${endCharacter}`;
}

function workspaceRelativePath(document: vscode.TextDocument): string {
  if (document.uri.scheme === 'file') {
    return vscode.workspace.asRelativePath(document.uri, false);
  }
  return document.fileName;
}

function inferValidationCommands(document: vscode.TextDocument): string[] {
  const fileName = document.fileName.toLowerCase();
  const normalizedFileName = fileName.replace(/\\/g, '/');
  const workspaceFolder = vscode.workspace.getWorkspaceFolder(document.uri);
  const root = workspaceFolder?.uri.fsPath || '';
  const commands = new Set<string>();

  if (/\.(ts|tsx|js|jsx)$/.test(fileName)) {
    if (root) {
      commands.add('npm run lint');
      commands.add('npm test');
      commands.add('npm run compile');
    } else {
      commands.add('npm run lint');
    }
  } else if (fileName.endsWith('.go')) {
    commands.add('go test ./...');
  } else if (fileName.endsWith('.ps1')) {
    commands.add('powershell -NoProfile -ExecutionPolicy Bypass -File scripts\\pre-commit-local.ps1 -PlanOnly');
  } else if (fileName.endsWith('.py')) {
    commands.add('python -m pytest');
  } else if (fileName.endsWith('.md')) {
    commands.add('powershell -NoProfile -ExecutionPolicy Bypass -File scripts\\pre-commit-local.ps1 -PlanOnly');
  }

  if (root && normalizedFileName.startsWith(`${root.toLowerCase().replace(/\\/g, '/')}/vscode-extension/`)) {
    commands.clear();
    commands.add('cd vscode-extension; npm run compile');
  }
  return Array.from(commands).slice(0, 3);
}

function formatRecentFailure(failure: RecentFailedValidation): string {
  const lines = [
    failure.status ? `- 状态：${failure.status}` : '',
    failure.sessionId ? `- Session：${failure.sessionId}` : '',
    failure.runId ? `- Run：${failure.runId}` : '',
    failure.command ? `- 命令：${failure.command}` : '',
    failure.summary ? `- 摘要：${failure.summary}` : '',
  ].filter(Boolean);
  return lines.length > 0 ? lines.join('\n') : '- 未读取到最近失败验证。';
}
