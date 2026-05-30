import { describe, it, expect } from 'vitest'
import { validationStatusLabel, formatFinalReport } from './streamEvents'

describe('validationStatusLabel', () => {
  it('returns 通过 for passed', () => {
    expect(validationStatusLabel('passed')).toBe('通过')
  })

  it('returns 失败 for failed', () => {
    expect(validationStatusLabel('failed')).toBe('失败')
  })

  it('returns 跳过 for skipped', () => {
    expect(validationStatusLabel('skipped')).toBe('跳过')
  })

  it('returns 未验证 for not_run', () => {
    expect(validationStatusLabel('not_run')).toBe('未验证')
  })

  it('returns 等待 for pending', () => {
    expect(validationStatusLabel('pending')).toBe('等待')
  })

  it('returns 运行中 for running', () => {
    expect(validationStatusLabel('running')).toBe('运行中')
  })

  it('returns the raw status for unknown values', () => {
    expect(validationStatusLabel('unknown_status')).toBe('unknown_status')
  })

  it('returns 未知 for empty string', () => {
    expect(validationStatusLabel('')).toBe('未知')
  })
})

describe('formatFinalReport', () => {
  it('uses summary when provided', () => {
    const result = formatFinalReport({ summary: '任务完成' } as any)
    expect(result).toContain('任务完成')
  })

  it('falls back to status label when summary is empty', () => {
    const result = formatFinalReport({ status: 'not_run' } as any)
    expect(result).toContain('未验证')
    expect(result).not.toContain('not_run')
  })

  it('includes changed files', () => {
    const result = formatFinalReport({
      summary: 'ok',
      changed_files: [{ path: 'src/a.go' }, { path: 'src/b.go' }],
    } as any)
    expect(result).toContain('改动文件：src/a.go、src/b.go')
  })

  it('includes validation status', () => {
    const result = formatFinalReport({
      summary: 'ok',
      validation: { status: 'passed', results: [] },
    } as any)
    expect(result).toContain('验证：通过')
  })

  it('includes validation detail results', () => {
    const result = formatFinalReport({
      summary: 'ok',
      validation: {
        status: 'passed',
        results: [
          { id: 'go-test', title: 'Go Tests', status: 'passed' },
          { id: 'lint', title: 'Lint', status: 'failed' },
        ],
      },
    } as any)
    expect(result).toContain('Go Tests：通过')
    expect(result).toContain('Lint：失败')
  })

  it('shows localized not_run in validation', () => {
    const result = formatFinalReport({
      summary: 'ok',
      validation: { status: 'not_run', results: [] },
    } as any)
    expect(result).toContain('验证：未验证')
    expect(result).not.toContain('not_run')
  })

  it('includes retry count when > 0', () => {
    const result = formatFinalReport({ summary: 'ok', retry_count: 2 } as any)
    expect(result).toContain('重试：2 次')
  })

  it('omits retry count when 0', () => {
    const result = formatFinalReport({ summary: 'ok', retry_count: 0 } as any)
    expect(result).not.toContain('重试')
  })

  it('includes remaining risks', () => {
    const result = formatFinalReport({
      summary: 'ok',
      remaining_risks: ['未覆盖边界场景', '性能未测试'],
    } as any)
    expect(result).toContain('风险：未覆盖边界场景；性能未测试')
  })

  it('includes next steps', () => {
    const result = formatFinalReport({
      summary: 'ok',
      next_steps: ['补充单元测试', '人工复核'],
    } as any)
    expect(result).toContain('下一步：补充单元测试；人工复核')
  })

  it('limits risks to 3 and next steps to 2', () => {
    const result = formatFinalReport({
      summary: 'ok',
      remaining_risks: ['r1', 'r2', 'r3', 'r4'],
      next_steps: ['n1', 'n2', 'n3'],
    } as any)
    expect(result).toContain('r1；r2；r3')
    expect(result).not.toContain('r4')
    expect(result).toContain('n1；n2')
    expect(result).not.toContain('n3')
  })

  it('produces complete report with all fields', () => {
    const result = formatFinalReport({
      summary: '任务已完成，自动验证通过。',
      changed_files: [{ path: 'a.go' }],
      validation: { status: 'passed', results: [{ id: 'test', title: 'Tests', status: 'passed' }] },
      retry_count: 1,
      remaining_risks: ['未覆盖边界'],
      next_steps: ['人工复核'],
    } as any)
    expect(result).toContain('任务已完成')
    expect(result).toContain('改动文件：a.go')
    expect(result).toContain('验证：通过')
    expect(result).toContain('Tests：通过')
    expect(result).toContain('重试：1 次')
    expect(result).toContain('风险：未覆盖边界')
    expect(result).toContain('下一步：人工复核')
  })
})
