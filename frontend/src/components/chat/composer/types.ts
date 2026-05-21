export interface SlashCommand {
  name: string
  description: string
  type: string
  argument_hint?: string
}

export interface FileMention {
  name: string
  path: string
  isDir: boolean
}

export type AutocompleteMode = 'slash' | 'file'

export interface PendingAutocomplete {
  text: string
  trigger: string
  id: number
}
