import { useSyncExternalStore } from 'react'
import type { TranslationKey } from '../i18n'
import { readJSON, writeJSON } from './storage'

export type ShortcutActionId =
  | 'commandCenter'
  | 'newSession'
  | 'toggleTerminal'
  | 'toggleInspector'
  | 'sendMessage'
  | 'toggleZen'
  | 'openSettings'
  | 'copyLastAssistant'

export interface ShortcutAction {
  id: ShortcutActionId
  labelKey: TranslationKey
  defaultBinding: string
}

export interface FixedShortcut {
  id: string
  labelKey: TranslationKey
  binding: string
}

export type ShortcutConfig = Record<ShortcutActionId, string>

const STORAGE_KEY = 'alaric-shortcuts'
const CHANGE_EVENT = 'alaric-shortcuts-changed'

export const shortcutActions: ShortcutAction[] = [
  { id: 'commandCenter', labelKey: 'help.cmdPalette', defaultBinding: 'Ctrl+K' },
  { id: 'newSession', labelKey: 'help.newSession', defaultBinding: 'Ctrl+N' },
  { id: 'toggleTerminal', labelKey: 'help.toggleTerminal', defaultBinding: 'Ctrl+J' },
  { id: 'toggleInspector', labelKey: 'help.toggleInspector', defaultBinding: 'Ctrl+I' },
  { id: 'sendMessage', labelKey: 'help.send', defaultBinding: 'Ctrl+Enter' },
  { id: 'toggleZen', labelKey: 'shortcuts.toggleZen', defaultBinding: 'Ctrl+Z' },
  { id: 'openSettings', labelKey: 'shortcuts.openSettings', defaultBinding: 'Ctrl+,' },
  { id: 'copyLastAssistant', labelKey: 'shortcuts.copyLastAssistant', defaultBinding: 'Ctrl+Shift+C' },
]

export const fixedShortcuts: FixedShortcut[] = [
  { id: 'newline', labelKey: 'help.newline', binding: 'Shift+Enter' },
  { id: 'showHelp', labelKey: 'help.showHelp', binding: '?' },
  { id: 'close', labelKey: 'help.close', binding: 'Escape' },
]

export const defaultShortcutConfig = shortcutActions.reduce((acc, action) => {
  acc[action.id] = action.defaultBinding
  return acc
}, {} as ShortcutConfig)

let currentConfig = readShortcutConfig()

export function getShortcutConfig(): ShortcutConfig {
  return currentConfig
}

export function getShortcutBinding(actionId: ShortcutActionId): string {
  return currentConfig[actionId] || defaultShortcutConfig[actionId]
}

export function saveShortcutConfig(config: ShortcutConfig): ShortcutConfig {
  currentConfig = normalizeConfig(config)
  writeJSON(STORAGE_KEY, currentConfig)
  window.dispatchEvent(new CustomEvent(CHANGE_EVENT, { detail: currentConfig }))
  return currentConfig
}

export function setShortcutBinding(actionId: ShortcutActionId, binding: string): ShortcutConfig {
  return saveShortcutConfig({ ...currentConfig, [actionId]: binding })
}

export function resetShortcutConfig(): ShortcutConfig {
  return saveShortcutConfig(defaultShortcutConfig)
}

export function resetShortcutBinding(actionId: ShortcutActionId): ShortcutConfig {
  return setShortcutBinding(actionId, defaultShortcutConfig[actionId])
}

export function useShortcutConfig(): ShortcutConfig {
  return useSyncExternalStore(subscribe, getShortcutSnapshot, getShortcutSnapshot)
}

export function shortcutFromKeyboardEvent(event: Pick<KeyboardEvent, 'key' | 'ctrlKey' | 'metaKey' | 'shiftKey' | 'altKey'>): string {
  const key = normalizeKey(event.key)
  if (!key) return ''
  const parts: string[] = []
  if (event.ctrlKey || event.metaKey) parts.push('Ctrl')
  if (event.shiftKey && key !== '?') parts.push('Shift')
  if (event.altKey) parts.push('Alt')
  parts.push(key)
  return parts.join('+')
}

export function isValidShortcut(binding: string): boolean {
  const parts = binding.split('+').filter(Boolean)
  if (parts.length === 0) return false
  const key = parts[parts.length - 1]
  const hasModifier = parts.length > 1
  if (key === '?' || key === 'Escape') return true
  return hasModifier && key.length > 0
}

export function formatShortcut(binding: string, separator = '+'): string {
  return binding.split('+').join(separator)
}

export function getShortcutConflicts(config: ShortcutConfig): Map<string, ShortcutActionId[]> {
  const seen = new Map<string, ShortcutActionId[]>()
  for (const action of shortcutActions) {
    const binding = config[action.id]
    const list = seen.get(binding) || []
    list.push(action.id)
    seen.set(binding, list)
  }
  for (const [binding, ids] of [...seen.entries()]) {
    if (ids.length < 2) seen.delete(binding)
  }
  return seen
}

export function wouldConflict(config: ShortcutConfig, actionId: ShortcutActionId, binding: string): ShortcutActionId | undefined {
  return shortcutActions.find((action) => action.id !== actionId && config[action.id] === binding)?.id
}

export function getShortcutConflictLabelKey(config: ShortcutConfig, actionId: ShortcutActionId, binding: string): TranslationKey | undefined {
  const actionConflict = shortcutActions.find((action) => action.id !== actionId && config[action.id] === binding)
  if (actionConflict) return actionConflict.labelKey
  return fixedShortcuts.find((fixed) => fixed.binding === binding)?.labelKey
}

function readShortcutConfig(): ShortcutConfig {
  return normalizeConfig(readJSON<Partial<ShortcutConfig>>(STORAGE_KEY, {}))
}

function normalizeConfig(raw: Partial<ShortcutConfig>): ShortcutConfig {
  const config = { ...defaultShortcutConfig }
  for (const action of shortcutActions) {
    const binding = typeof raw[action.id] === 'string' ? raw[action.id] : ''
    if (binding && isValidShortcut(binding)) config[action.id] = binding
  }
  return config
}

function normalizeKey(rawKey: string): string {
  if (!rawKey) return ''
  if (rawKey === 'Control' || rawKey === 'Meta' || rawKey === 'Shift' || rawKey === 'Alt') return ''
  if (rawKey === ' ') return 'Space'
  if (rawKey === 'Esc') return 'Escape'
  if (rawKey === 'ArrowUp' || rawKey === 'ArrowDown' || rawKey === 'ArrowLeft' || rawKey === 'ArrowRight') return rawKey
  if (rawKey.length === 1) {
    if (rawKey === '?') return '?'
    return rawKey.toUpperCase()
  }
  return rawKey
}

function subscribe(callback: () => void) {
  window.addEventListener(CHANGE_EVENT, callback)
  return () => window.removeEventListener(CHANGE_EVENT, callback)
}

function getShortcutSnapshot() {
  return currentConfig
}
