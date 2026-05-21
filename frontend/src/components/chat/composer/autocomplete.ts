import type { AutocompleteMode, FileMention, SlashCommand } from './types'

export const frontendOnlyCommands: string[] = ['copy', 'export', 'zen']

export const builtinFrontendCommands: SlashCommand[] = [
  { name: 'copy', description: '复制最后一条 AI 回复到剪贴板', type: 'slash' },
  { name: 'export', description: '导出当前对话为 Markdown 文件', type: 'slash' },
  { name: 'zen', description: '切换 Zen 模式（全屏沉浸编码）', type: 'slash' },
]

export function buildCustomCommands(commands: Array<{ name: string; description: string }>): SlashCommand[] {
  return commands.map((c) => ({ name: c.name, description: c.description || '自定义命令', type: 'slash' as const }))
}

export function getMatchingFiles(mode: AutocompleteMode | null, files: FileMention[], query: string): FileMention[] {
  if (mode !== 'file') return []
  return files.filter((f) => f.name.toLowerCase().includes(query) || f.path.toLowerCase().includes(query)).slice(0, 10)
}

export function getMatchingCommands(mode: AutocompleteMode | null, commands: SlashCommand[], query: string): SlashCommand[] {
  if (mode !== 'slash') return []
  return (query ? commands.filter((c) => c.name.includes(query)) : commands).slice(0, 8)
}

export function getAutocompleteItems(mode: AutocompleteMode | null, files: FileMention[], commands: SlashCommand[]): Array<FileMention | SlashCommand> {
  if (mode === 'file') return files
  if (mode === 'slash') return commands
  return []
}
