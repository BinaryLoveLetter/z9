import { describe, it, expect } from 'vitest'
import {
  frontendOnlyCommands,
  builtinFrontendCommands,
  buildCustomCommands,
  getMatchingFiles,
  getMatchingCommands,
  getAutocompleteItems,
} from './autocomplete'
import type { FileMention, SlashCommand } from './types'

describe('frontendOnlyCommands', () => {
  it('contains copy, export, zen', () => {
    expect(frontendOnlyCommands).toEqual(['copy', 'export', 'zen'])
  })
})

describe('builtinFrontendCommands', () => {
  it('has 3 commands with correct types', () => {
    expect(builtinFrontendCommands).toHaveLength(3)
    for (const cmd of builtinFrontendCommands) {
      expect(cmd.type).toBe('slash')
      expect(cmd.name).toBeTruthy()
      expect(cmd.description).toBeTruthy()
    }
  })
})

describe('buildCustomCommands', () => {
  it('converts to SlashCommand format', () => {
    const result = buildCustomCommands([{ name: 'deploy', description: 'Deploy app' }])
    expect(result).toHaveLength(1)
    expect(result[0].name).toBe('deploy')
    expect(result[0].description).toBe('Deploy app')
    expect(result[0].type).toBe('slash')
  })

  it('uses default description for empty', () => {
    const result = buildCustomCommands([{ name: 'test', description: '' }])
    expect(result[0].description).toBe('自定义命令')
  })

  it('returns empty for empty input', () => {
    expect(buildCustomCommands([])).toEqual([])
  })
})

describe('getMatchingFiles', () => {
  const files: FileMention[] = [
    { name: 'main.go', path: 'src/main.go', isDir: false },
    { name: 'utils.ts', path: 'src/utils.ts', isDir: false },
    { name: 'README.md', path: 'README.md', isDir: false },
  ]

  it('returns empty when mode is not file', () => {
    expect(getMatchingFiles(null, files, 'main')).toEqual([])
    expect(getMatchingFiles('slash', files, 'main')).toEqual([])
  })

  it('matches by name', () => {
    const result = getMatchingFiles('file', files, 'main')
    expect(result).toHaveLength(1)
    expect(result[0].name).toBe('main.go')
  })

  it('matches by path', () => {
    const result = getMatchingFiles('file', files, 'src/')
    expect(result).toHaveLength(2)
  })

  it('is case insensitive for file name', () => {
    const result = getMatchingFiles('file', files, 'readme')
    expect(result).toHaveLength(1)
  })

  it('limits to 10 results', () => {
    const manyFiles = Array.from({ length: 20 }, (_, i) => ({ name: `file${i}.ts`, path: `src/file${i}.ts`, isDir: false }))
    expect(getMatchingFiles('file', manyFiles, 'file')).toHaveLength(10)
  })
})

describe('getMatchingCommands', () => {
  const commands: SlashCommand[] = [
    { name: 'compact', description: 'Compact context', type: 'slash' },
    { name: 'commit', description: 'Commit changes', type: 'slash' },
    { name: 'help', description: 'Show help', type: 'slash' },
  ]

  it('returns empty when mode is not slash', () => {
    expect(getMatchingCommands(null, commands, 'com')).toEqual([])
    expect(getMatchingCommands('file', commands, 'com')).toEqual([])
  })

  it('matches by name prefix', () => {
    const result = getMatchingCommands('slash', commands, 'com')
    expect(result).toHaveLength(2)
    expect(result.map((c) => c.name)).toContain('compact')
    expect(result.map((c) => c.name)).toContain('commit')
  })

  it('returns all when query is empty', () => {
    const result = getMatchingCommands('slash', commands, '')
    expect(result).toHaveLength(3)
  })

  it('limits to 8 results', () => {
    const manyCmds = Array.from({ length: 20 }, (_, i) => ({ name: `cmd${i}`, description: '', type: 'slash' as const }))
    expect(getMatchingCommands('slash', manyCmds, 'cmd')).toHaveLength(8)
  })
})

describe('getAutocompleteItems', () => {
  const files: FileMention[] = [{ name: 'a.go', path: 'a.go', isDir: false }]
  const commands: SlashCommand[] = [{ name: 'help', description: '', type: 'slash' }]

  it('returns files in file mode', () => {
    expect(getAutocompleteItems('file', files, commands)).toEqual(files)
  })

  it('returns commands in slash mode', () => {
    expect(getAutocompleteItems('slash', files, commands)).toEqual(commands)
  })

  it('returns empty for null mode', () => {
    expect(getAutocompleteItems(null, files, commands)).toEqual([])
  })
})
