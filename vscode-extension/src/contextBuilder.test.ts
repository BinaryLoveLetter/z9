import { describe, it, expect, vi } from 'vitest'

// Mock vscode 模块，contextBuilder.ts 在运行时依赖 vscode，
// 但被测函数 buildFixPrompt/buildExplainPrompt/shellQuoteForTerminal 不调用任何 vscode API。
vi.mock('vscode', () => ({}))

import { buildFixPrompt, buildExplainPrompt, shellQuoteForTerminal } from './contextBuilder'
import type { EditorContext, RecentFailedValidation } from './contextBuilder'

function makeContext(overrides: Partial<EditorContext> = {}): EditorContext {
  return {
    absolutePath: '/repo/src/app.ts',
    relativePath: 'src/app.ts',
    languageId: 'typescript',
    selectionRange: '10:1-10:20',
    hasSelection: true,
    code: 'const x = 1;',
    diagnostics: ['- error 10:1-10:5 (eslint): semicolon missing'],
    validationCommands: ['npm run lint', 'npm test'],
    ...overrides,
  }
}

function makeFailure(overrides: Partial<RecentFailedValidation> = {}): RecentFailedValidation {
  return {
    sessionId: 'sess-1',
    runId: 'run-1',
    status: 'failed',
    command: 'npm test',
    summary: '2 tests failed',
    ...overrides,
  }
}

describe('buildFixPrompt', () => {
  it('contains fix instruction header and constraints', () => {
    const prompt = buildFixPrompt(makeContext(), null)
    expect(prompt).toContain('请修复当前 VS Code 文件中的代码问题。')
    expect(prompt).toContain('不要臆想不存在的接口')
    expect(prompt).toContain('最小可验证改动')
  })

  it('includes file path, language, and selection range', () => {
    const prompt = buildFixPrompt(makeContext(), null)
    expect(prompt).toContain('src/app.ts')
    expect(prompt).toContain('/repo/src/app.ts')
    expect(prompt).toContain('typescript')
    expect(prompt).toContain('10:1-10:20')
  })

  it('includes diagnostics when present', () => {
    const prompt = buildFixPrompt(makeContext({ diagnostics: ['- error 5:1: undefined var'] }), null)
    expect(prompt).toContain('- error 5:1: undefined var')
  })

  it('shows no-diagnostics fallback when diagnostics empty', () => {
    const prompt = buildFixPrompt(makeContext({ diagnostics: [] }), null)
    expect(prompt).toContain('当前选区/行没有 VS Code 诊断')
  })

  it('includes validation commands when present', () => {
    const prompt = buildFixPrompt(makeContext(), null)
    expect(prompt).toContain('- npm run lint')
    expect(prompt).toContain('- npm test')
  })

  it('shows fallback when validation commands empty', () => {
    const prompt = buildFixPrompt(makeContext({ validationCommands: [] }), null)
    expect(prompt).toContain('运行项目中最小相关验证')
  })

  it('includes recent failure details when provided', () => {
    const prompt = buildFixPrompt(makeContext(), makeFailure())
    expect(prompt).toContain('sess-1')
    expect(prompt).toContain('run-1')
    expect(prompt).toContain('npm test')
    expect(prompt).toContain('2 tests failed')
    expect(prompt).toContain('failed')
  })

  it('shows no-failure fallback when recentFailure is null', () => {
    const prompt = buildFixPrompt(makeContext(), null)
    expect(prompt).toContain('未读取到最近失败验证')
  })

  it('indicates no selection in range line when hasSelection is false', () => {
    const prompt = buildFixPrompt(makeContext({ hasSelection: false }), null)
    expect(prompt).toContain('未选择代码')
  })

  it('includes code block with language', () => {
    const prompt = buildFixPrompt(makeContext({ code: 'console.log(1)' }), null)
    expect(prompt).toContain('```typescript')
    expect(prompt).toContain('console.log(1)')
  })
})

describe('buildExplainPrompt', () => {
  it('contains explain instruction header and requirements', () => {
    const prompt = buildExplainPrompt(makeContext(), null)
    expect(prompt).toContain('请解释当前 VS Code 上下文中的代码。')
    expect(prompt).toContain('结合文件路径、语言、选区范围和诊断信息')
    expect(prompt).toContain('不要臆想业务')
  })

  it('includes context same as fix prompt', () => {
    const prompt = buildExplainPrompt(makeContext(), makeFailure())
    expect(prompt).toContain('src/app.ts')
    expect(prompt).toContain('typescript')
    expect(prompt).toContain('sess-1')
    expect(prompt).toContain('2 tests failed')
  })

  it('shows no-failure fallback when recentFailure is undefined', () => {
    const prompt = buildExplainPrompt(makeContext(), undefined)
    expect(prompt).toContain('未读取到最近失败验证')
  })
})

describe('shellQuoteForTerminal', () => {
  it('wraps plain string in double quotes', () => {
    expect(shellQuoteForTerminal('hello')).toBe('"hello"')
  })

  it('escapes double quotes with PowerShell backtick-quote', () => {
    expect(shellQuoteForTerminal('say "hi"')).toBe('"say `"hi`""')
  })

  it('escapes newlines as literal \\n', () => {
    expect(shellQuoteForTerminal('line1\nline2')).toBe('"line1\\nline2"')
    expect(shellQuoteForTerminal('line1\r\nline2')).toBe('"line1\\nline2"')
  })

  it('escapes backticks by doubling them', () => {
    expect(shellQuoteForTerminal('run `cmd`')).toBe('"run ``cmd``"')
  })

  it('escapes dollar signs with backtick prefix', () => {
    expect(shellQuoteForTerminal('cost $5')).toBe('"cost `$5"')
  })

  it('handles empty string', () => {
    expect(shellQuoteForTerminal('')).toBe('""')
  })

  it('handles string with all special characters', () => {
    const result = shellQuoteForTerminal('a"b\nc`d$e')
    expect(result).toBe('"a`"b\\nc``d`$e"')
  })
})
