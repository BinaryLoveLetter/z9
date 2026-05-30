import type { AutocompleteMode, FileMention, SlashCommand } from './types'
import { t } from '../../../i18n'

export const frontendOnlyCommands: string[] = ['copy', 'export', 'zen']

export const builtinFrontendCommands: SlashCommand[] = [
  { name: 'copy', description: t('command.copy'), type: 'slash' },
  { name: 'export', description: t('command.export'), type: 'slash' },
  { name: 'zen', description: t('command.zen'), type: 'slash' },
]

export function buildCustomCommands(commands: Array<{ name: string; description: string }>): SlashCommand[] {
  return commands.map((c) => ({ name: c.name, description: c.description || t('command.custom'), type: 'slash' as const }))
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
