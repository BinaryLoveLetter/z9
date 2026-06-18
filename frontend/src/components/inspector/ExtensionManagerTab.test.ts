import { describe, expect, it, vi } from 'vitest'
import {
  appendExtensionHealthEntry,
  appendExtensionLocalAction,
  mcpNameFromExtensionId,
  type ExtensionItem,
} from './ExtensionManagerTab'

const mcpItem: ExtensionItem = {
  id: 'mcp:filesystem',
  type: 'mcp',
  name: 'filesystem',
  status: 'ready',
  enabled: true,
  risk: 'low',
  health: 'ok',
}

describe('ExtensionManagerTab helpers', () => {
  it('extracts MCP names from extension ids', () => {
    expect(mcpNameFromExtensionId('mcp:filesystem')).toBe('filesystem')
    expect(mcpNameFromExtensionId('skill:repo-scan')).toBe('')
  })

  it('records dry-run health with failed and warning counts', () => {
    vi.spyOn(Date, 'now').mockReturnValue(1234)
    const history = appendExtensionHealthEntry([], mcpItem, {
      ok: false,
      id: mcpItem.id,
      status: 'failed',
      checks: [
        { name: 'entry', status: 'passed' },
        { name: 'env:KEY', status: 'warning' },
        { name: 'path', status: 'failed' },
      ],
    })

    expect(history).toEqual([{
      id: 'mcp:filesystem',
      name: 'filesystem',
      status: 'failed',
      checked_at: 1234,
      failed: 1,
      warnings: 1,
    }])
  })

  it('keeps only the latest local action per extension id at the front', () => {
    const actions = appendExtensionLocalAction([
      { id: 'mcp:filesystem', name: 'filesystem', previous_enabled: true, next_enabled: false, changed_at: 1 },
      { id: 'mcp:other', name: 'other', previous_enabled: false, next_enabled: true, changed_at: 2 },
    ], { id: 'mcp:filesystem', name: 'filesystem', previous_enabled: false, next_enabled: true, changed_at: 3 })

    expect(actions).toEqual([
      { id: 'mcp:filesystem', name: 'filesystem', previous_enabled: false, next_enabled: true, changed_at: 3 },
      { id: 'mcp:other', name: 'other', previous_enabled: false, next_enabled: true, changed_at: 2 },
    ])
  })
})
