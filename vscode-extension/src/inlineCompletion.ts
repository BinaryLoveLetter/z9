/**
 * 触发字符检查：判断当前位置是否应该跳过补全。
 *
 * 跳过场景：
 * - 语句/块结束符号后（; } ）— 这些符号通常表示语句或块结束，不需要补全
 * - 注释行（// 或 # 开头）— 注释内容不需要代码补全
 * - 空行（只有空白）— 空行通常不需要补全（由最少 3 字符检查覆盖，但显式检查更清晰）
 *
 * 不跳过的场景：
 * - ) 后 — 可能是链式调用（func().something）
 * - ] 后 — 可能是索引访问（arr[0].something）
 * - . 后 — 链式访问，需要补全
 */
export function shouldSkipCompletion(prefix: string): boolean {
  const trimmedEnd = prefix.trimEnd();
  if (trimmedEnd.length === 0) return true; // 空行

  const lastChar = trimmedEnd[trimmedEnd.length - 1];
  // 语句/块结束符号后跳过
  if (lastChar === ';' || lastChar === '}') return true;

  // 注释行跳过
  const trimmedStart = prefix.trimStart();
  if (trimmedStart.startsWith('//') || trimmedStart.startsWith('#')) return true;

  return false;
}

import * as vscode from 'vscode';

/**
 * 补全后处理：去除 LLM 返回的重复前缀代码。
 *
 * 场景：LLM 忽略 "do not repeat code before [CURSOR]" 指令，返回的补全开头
 * 与光标前已输入的内容重复。例如：
 *   prefix = "const x = "，completion = "const x = 1;" → 去重后 "1;"
 *   prefix = "function foo("，completion = "function foo() {" → 去重后 ") {"
 *
 * 安全策略：
 * - prefixContent 末尾必须是分隔符（非字母数字下划线），避免误匹配变量名
 *   例如 prefix = "x"，completion = "xyz" 不应去重
 * - prefixContent 为空时不处理
 * - completion 第一行完全等于 prefixContent 时去掉整行（避免空行）
 *
 * @param completion LLM 返回的补全文本
 * @param prefix 光标所在行从行首到光标位置的内容
 * @returns 去重后的补全文本
 */
export function deduplicatePrefix(completion: string, prefix: string): string {
  if (!completion || !prefix) return completion;

  // 提取 prefix 最后一行（光标所在行）的非空白内容
  const prefixLine = prefix.split('\n').pop() || '';
  const prefixContent = prefixLine.trimStart();
  if (prefixContent.length === 0) return completion;

  // 安全检查：prefixContent 末尾必须是分隔符（非字母数字下划线）
  // 避免 prefix = "x" 误匹配 completion = "xyz"
  const lastChar = prefixContent[prefixContent.length - 1];
  if (/[a-zA-Z0-9_]/.test(lastChar)) return completion;

  const lines = completion.split('\n');
  const firstLine = lines[0];
  const firstContent = firstLine.trimStart();

  // completion 第一行不以 prefixContent 开头，无需去重
  if (!firstContent.startsWith(prefixContent)) return completion;

  // 保留 completion 第一行的前导缩进
  const leadingWhitespace = firstLine.slice(0, firstLine.length - firstContent.length);

  // completion 第一行完全等于 prefixContent：去掉整行避免空行
  if (firstContent === prefixContent) {
    return lines.slice(1).join('\n');
  }

  // 去掉重叠部分，保留剩余内容
  const remaining = firstContent.slice(prefixContent.length);
  lines[0] = leadingWhitespace + remaining;
  return lines.join('\n');
}

/**
 * 生成缓存 key：基于 prefix 和 suffix 的内容。
 *
 * 使用 \u0000 分隔符避免 prefix 和 suffix 拼接时产生歧义。
 * 限制各部分长度避免内存浪费（前缀和后缀各最多 200 字符）。
 *
 * @param prefix 光标前的上下文代码
 * @param suffix 光标后的上下文代码
 * @returns 缓存 key 字符串
 */
export function cacheKey(prefix: string, suffix: string): string {
  const maxLen = 200;
  const p = prefix.length > maxLen ? prefix.slice(0, maxLen) : prefix;
  const s = suffix.length > maxLen ? suffix.slice(0, maxLen) : suffix;
  return p + '\u0000' + s;
}

/**
 * 检查缓存条目是否有效（未过期）。
 *
 * @param entry 缓存条目，包含结果和时间戳
 * @param now 当前时间戳（毫秒）
 * @param ttl 生存时间（毫秒）
 * @returns true 表示缓存有效
 */
export function isCacheValid(entry: { result: string; ts: number }, now: number, ttl: number): boolean {
  return now - entry.ts < ttl;
}

/**
 * 查找上下文起始行：向前扫描直到遇到空行或达到最大行数限制。
 *
 * 目的：在函数/代码块边界处截取，避免截断在函数中间导致上下文不完整。
 * 空行通常表示函数/代码块之间的分隔，从空行的下一行开始截取能提供更完整的上下文。
 *
 * @param lines 文件所有行的数组
 * @param cursorLine 光标所在行号
 * @param maxLines 最大向前扫描行数
 * @returns 上下文起始行号
 */
export function findContextStartLine(lines: string[], cursorLine: number, maxLines: number): number {
  const start = Math.max(0, cursorLine - maxLines);
  // 从 cursorLine - 1 向前扫描，遇到空行时停止（上下文从空行的下一行开始）
  for (let i = cursorLine - 1; i > start; i--) {
    if (lines[i].trim().length === 0) {
      return i + 1; // 空行的下一行开始
    }
  }
  return start;
}

/**
 * 查找上下文结束行：向后扫描直到遇到空行或达到最大行数限制。
 *
 * @param lines 文件所有行的数组
 * @param cursorLine 光标所在行号
 * @param maxLines 最大向后扫描行数
 * @returns 上下文结束行号（不包含，用于 slice 等操作）
 */
export function findContextEndLine(lines: string[], cursorLine: number, maxLines: number): number {
  const end = Math.min(lines.length, cursorLine + 1 + maxLines);
  // 从 cursorLine + 1 向后扫描，遇到空行时停止（上下文到空行前结束）
  for (let i = cursorLine + 1; i < end; i++) {
    if (lines[i].trim().length === 0) {
      return i; // 到空行前结束（不包含空行）
    }
  }
  return end;
}

/**
 * 缩进对齐：去掉补全每行与 currentIndent 相同的前缀，避免与光标位置缩进叠加。
 *
 * 场景：光标在 "    |"（4 空格缩进后），LLM 返回 "    console.log(x);"
 * （自带 4 空格），直接插入会变成 8 空格。去掉前缀后变成 "console.log(x);"，
 * 插入后由光标位置自然补上 4 空格，结果正确。
 *
 * 规则：
 * - currentIndent 为空时直接返回原文本
 * - 只处理以 currentIndent 开头的行，避免破坏 LLM 故意的更深缩进
 * - 空行保持原样
 */
export function alignIndent(text: string, currentIndent: string): string {
  if (!currentIndent) return text;
  const lines = text.split('\n');
  const alignedLines = lines.map((line) => {
    if (line.startsWith(currentIndent)) {
      return line.slice(currentIndent.length);
    }
    return line;
  });
  return alignedLines.join('\n');
}

/**
 * 多行补全缩进推断：基于最小公共缩进重新对齐，保持相对缩进。
 *
 * 解决 alignIndent 无法处理"LLM 返回缩进与光标位置不一致"的问题。
 *
 * 场景：光标在 "      |"（6 空格），LLM 返回：
 *   "    if (x) {\n        doSomething();\n    }"
 * alignIndent 无法处理（不以 6 空格开头），inferIndent 会：
 * 1. 提取 minIndent = "    "（4 空格）
 * 2. 每行去掉 minIndent 前缀
 * 3. 第一行不加 currentIndent（光标位置补上）
 * 4. 后续行加上 currentIndent（作为新行插入时保持缩进）
 * 结果："if (x) {\n      doSomething();\n      }"
 * 插入后（光标 6 空格）："      if (x) {\n          doSomething();\n      }"
 *
 * 规则：
 * - 单行补全：直接 trimStart，由光标位置补上缩进
 * - 多行补全：找出所有非空行的最小前导空白作为 minIndent
 * - 每行去掉 minIndent 前缀，空行保持空
 * - 第一行不加 currentIndent（InlineCompletionItem 第一行追加到光标位置）
 * - 后续行加上 currentIndent（作为新行插入，缩进保持 insertText 中的值）
 */
export function inferIndent(text: string, currentIndent: string): string {
  if (!text) return text;

  const lines = text.split('\n');
  if (lines.length === 0) return text;

  // 单行补全：直接去掉前导空白，由光标位置补上
  if (lines.length === 1) {
    return lines[0].trimStart();
  }

  // 多行补全：找出所有非空行的最小前导空白作为基准
  const nonEmptyLines = lines.filter((l) => l.trim().length > 0);
  if (nonEmptyLines.length === 0) return text;

  const minIndent = nonEmptyLines
    .map((l) => l.match(/^\s*/)?.[0] || '')
    .reduce((min, indent) => (indent.length < min.length ? indent : min));

  // 每行去掉 minIndent 前缀
  const strippedLines = lines.map((line) => {
    if (line.trim().length === 0) return ''; // 空行保持空
    if (line.startsWith(minIndent)) {
      return line.slice(minIndent.length);
    }
    return line.trimStart();
  });

  // 第一行不加 currentIndent（光标位置补上）
  // 后续行加上 currentIndent（作为新行插入时保持缩进）
  const adjustedLines = strippedLines.map((line, i) => {
    if (i === 0) return line;
    if (line.trim().length === 0) return ''; // 空行保持空
    return currentIndent + line;
  });

  return adjustedLines.join('\n');
}

export class InlineCompletionProvider implements vscode.InlineCompletionItemProvider {
  private _lastCall = 0;
  private _debounceMs = 300;
  // 补全结果缓存：避免相同上下文重复 API 调用
  private _cache = new Map<string, { result: string; ts: number }>();
  private _cacheMaxSize = 20;
  private _cacheTtl = 5 * 60 * 1000; // 5 分钟

  constructor(private readonly _apiUrl: string) {}

  async provideInlineCompletionItems(
    document: vscode.TextDocument,
    position: vscode.Position,
    _context: vscode.InlineCompletionContext,
    cancelToken: vscode.CancellationToken
  ): Promise<vscode.InlineCompletionItem[]> {
    // Skip large files
    if (document.lineCount > 500) return [];

    // Debounce: only trigger after user stops typing for 300ms
    const now = Date.now();
    this._lastCall = now;
    await new Promise((r) => setTimeout(r, this._debounceMs));
    if (this._lastCall !== now) return []; // Another call came in during wait
    if (cancelToken.isCancellationRequested) return []; // User moved cursor during debounce

    const line = position.line;
    const prefix = document.lineAt(line).text.substring(0, position.character);
    // Need at least 3 chars typed
    if (prefix.trim().length < 3) return [];
    // 触发字符优化：在语句/块结束符号后或注释行中跳过补全
    if (shouldSkipCompletion(prefix)) return [];

    try {
      const code = document.getText();
      const cursorOffset = document.offsetAt(position);
      // 上下文窗口智能截取：基于空行边界，避免截断在函数中间
      // 构建行数组用于边界扫描（文件最多 500 行，已在开头检查）
      const allLines: string[] = [];
      for (let i = 0; i < document.lineCount; i++) {
        allLines.push(document.lineAt(i).text);
      }
      const startLine = findContextStartLine(allLines, position.line, 50);
      const prefixStart = document.offsetAt(new vscode.Position(startLine, 0));
      const context = code.substring(prefixStart, cursorOffset);
      const endLine = findContextEndLine(allLines, position.line, 30);
      const suffixEnd = document.offsetAt(new vscode.Position(endLine, 0));
      const suffix = code.substring(cursorOffset, suffixEnd);

      // 检查缓存：相同上下文直接返回缓存结果，避免重复 API 调用
      const key = cacheKey(context, suffix);
      const cacheNow = Date.now();
      const cached = this._cache.get(key);
      if (cached && isCacheValid(cached, cacheNow, this._cacheTtl)) {
        return [new vscode.InlineCompletionItem(cached.result)];
      }

      // Detect language
      const lang = document.languageId || '';

      if (cancelToken.isCancellationRequested) return [];

      const res = await fetch(`${this._apiUrl}/api/start`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          message: `Complete the code at [CURSOR]. Return ONLY the text to insert at [CURSOR], do not repeat code before [CURSOR], no explanation, no markdown fences. Keep the completion short, ideally 1-5 lines.\n\nLanguage: ${lang}\n\n${context}[CURSOR]${suffix}`,
        }),
      });

      if (!res.ok) return [];
      const data = (await res.json()) as { request_id: string };
      const completion = await this._waitForCompletion(data.request_id, cancelToken);
      if (!completion || completion.length < 2) return [];

      // Clean: remove code fences if present
      const cleaned = completion
        .replace(/^```[\s\S]*?\n/, '')
        .replace(/\n```$/, '')
        .trim();

      if (cleaned.length < 2) return [];

      // 硬限制：补全最多 10 行，避免过长补全影响 inline 显示体验
      const lines = cleaned.split('\n');
      const truncated = lines.length > 10 ? lines.slice(0, 10).join('\n') : cleaned;

      // 补全后处理：去除 LLM 返回的重复前缀代码
      const deduplicated = deduplicatePrefix(truncated, prefix);

      // 缩进推断：基于最小公共缩进重新对齐，保持相对缩进
      const currentIndent = prefix.match(/^\s*/)?.[0] || '';
      const inferred = inferIndent(deduplicated, currentIndent);

      // 写入缓存：保存补全结果供下次使用
      this._cache.set(key, { result: inferred, ts: cacheNow });
      // LRU 淘汰：超过最大缓存数时删除最旧条目（Map 保持插入顺序）
      if (this._cache.size > this._cacheMaxSize) {
        const oldestKey = this._cache.keys().next().value;
        if (oldestKey) this._cache.delete(oldestKey);
      }

      return [new vscode.InlineCompletionItem(inferred)];
    } catch {
      return [];
    }
  }

  private async _waitForCompletion(requestId: string, cancelToken: vscode.CancellationToken): Promise<string | null> {
    const start = Date.now();
    const timeout = 15000; // 15s max

    while (Date.now() - start < timeout) {
      if (cancelToken.isCancellationRequested) return null; // User moved cursor, abort polling
      try {
        const res = await fetch(`${this._apiUrl}/api/poll?request_id=${requestId}&after=0`);
        const data = (await res.json()) as {
          events?: Array<{ type: string; data?: { text?: string } }>;
          done?: boolean;
        };
        if (data.done && data.events) {
          return data.events
            .filter((e) => e.type === 'delta')
            .map((e) => e.data?.text || '')
            .join('')
            .trim() || null;
        }
      } catch {
        return null;
      }
      await new Promise((r) => setTimeout(r, 500));
    }
    return null;
  }
}
