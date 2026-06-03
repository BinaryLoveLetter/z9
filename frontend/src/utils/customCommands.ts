import { readJSONArray, writeJSON } from './storage'

export interface CustomCommand {
  name: string
  description: string
  prompt: string
}

export function getCustomCommands(): CustomCommand[] {
  return readJSONArray<CustomCommand>('alaric-custom-commands')
}

export function saveCustomCommands(commands: CustomCommand[]) {
  writeJSON('alaric-custom-commands', commands)
}
