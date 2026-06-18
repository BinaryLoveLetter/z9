import { detectLang } from '../../utils/language'
import { api } from '../../services/api'
import { useChatStore } from '../../store/chatStore'
import { useSettingsStore } from '../../store/settingsStore'
import { useWorkspaceStore } from '../../store/workspaceStore'

interface WorkspaceFileResponse {
  content?: string
  lines?: string[]
  hash?: string
  size?: number
  line_count?: number
  truncated?: boolean
  can_edit?: boolean
  edit_blocked_reason?: string
  redacted?: boolean
}

export function insertSlashCommand(name: string) {
  useChatStore.getState().setInput(`/${name}`)
  document.dispatchEvent(new CustomEvent('alaric-focus-input'))
}

export function openWorkbenchTab(tab: string) {
  const settings = useSettingsStore.getState()
  settings.openWorkbenchPanel(tab)
  document.dispatchEvent(new CustomEvent('alaric-open-context-tab', { detail: { tab } }))
  if (settings.isMobile) settings.setMobileInspectorOpen(true)
}

export async function openWorkspaceFile(path: string, name = path) {
  const openTab = useWorkspaceStore.getState().openTab
  try {
    const data = await api.get<WorkspaceFileResponse>(`/workspace/file?path=${encodeURIComponent(path)}`)
    const content = data.content ?? (Array.isArray(data.lines) ? data.lines.join('\n') : '')
    openTab(path, content, detectLang(name), data.hash, {
      size: data.size,
      lineCount: data.line_count,
      truncated: data.truncated,
      canEdit: data.can_edit,
      editBlockedReason: data.edit_blocked_reason,
      redacted: data.redacted,
    })
  } catch (err) {
    console.warn('[commandCenterActions] 打开工作区文件失败', err)
    openTab(path, '', detectLang(name))
  }
  document.dispatchEvent(new CustomEvent('alaric-open-editor'))
}
