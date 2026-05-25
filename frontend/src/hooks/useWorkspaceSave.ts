import { useCallback } from 'react'
import { api } from '../services/api'
import { saveWorkspaceFile, WorkspaceSaveConflictError } from '../services/workspace'
import { useWorkspaceStore } from '../store/workspaceStore'
import { showDialog } from '../components/common/AppDialog'
import { showToast } from '../components/common/Toast'

interface WorkspaceFileResponse {
  content?: string
  hash?: string
  error?: string
}

type AfterSaved = () => void | Promise<void>

export function useWorkspaceSave(afterSaved?: AfterSaved) {
  return useCallback(async () => {
    const state = useWorkspaceStore.getState()
    const path = state.activeTab
    if (!path) return false
    const tab = state.openTabs[path]
    if (!tab) return false

    try {
      const resp = await saveWorkspaceFile(path, tab.content, tab.hash || '')
      if (resp.hash) {
        useWorkspaceStore.setState((s) => {
          const current = s.openTabs[path]
          if (!current) return {}
          return { openTabs: { ...s.openTabs, [path]: { ...current, hash: resp.hash, saved: true } } }
        })
      } else {
        state.markTabSaved(path)
      }
      showToast('已保存', 'success')
      await afterSaved?.()
      return true
    } catch (err) {
      if (err instanceof WorkspaceSaveConflictError) {
        const reload = await showDialog({
          title: '文件已在外部修改',
          message: `"${path}" 已在外部修改。重新加载会丢弃当前编辑内容；取消会保留当前未保存内容。`,
          type: 'confirm',
          confirmLabel: '重新加载',
          cancelLabel: '保留当前内容',
        })
        if (!reload) {
          showToast('已保留当前未保存内容', 'info')
          return false
        }
        try {
          const fresh = await api.get<WorkspaceFileResponse>(`/workspace/file?path=${encodeURIComponent(path)}`)
          useWorkspaceStore.setState((s) => {
            const current = s.openTabs[path]
            if (!current) return {}
            return {
              openTabs: {
                ...s.openTabs,
                [path]: { ...current, content: fresh.content || '', hash: fresh.hash, saved: true },
              },
            }
          })
          showToast('已重新加载外部版本', 'success')
        } catch {
          showToast('重新加载失败，请稍后重试', 'error')
        }
        return false
      }
      showToast(err instanceof Error ? err.message : '保存失败', 'error')
      return false
    }
  }, [afterSaved])
}
