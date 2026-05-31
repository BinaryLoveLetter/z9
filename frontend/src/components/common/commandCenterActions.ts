import { detectLang } from '../editor/MonacoEditor'
import { api } from '../../services/api'
import { useChatStore } from '../../store/chatStore'
import { useSettingsStore } from '../../store/settingsStore'
import { useWorkspaceStore } from '../../store/workspaceStore'

interface WorkspaceFileResponse {
  content?: string
  lines?: string[]
  hash?: string
}

export function insertSlashCommand(name: string) {
  useChatStore.getState().setInput(`/${name}`)
  document.dispatchEvent(new CustomEvent('alaric-focus-input'))
}

export function openWorkbenchTab(tab: string) {
  useSettingsStore.getState().openWorkbenchPanel(tab)
}

export async function openWorkspaceFile(path: string, name = path) {
  const openTab = useWorkspaceStore.getState().openTab
  try {
    const data = await api.get<WorkspaceFileResponse>(`/workspace/file?path=${encodeURIComponent(path)}`)
    const content = data.content ?? (Array.isArray(data.lines) ? data.lines.join('\n') : '')
    openTab(path, content, detectLang(name), data.hash)
  } catch {
    openTab(path, '', detectLang(name))
  }
  document.dispatchEvent(new CustomEvent('alaric-open-editor'))
}
