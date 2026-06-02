import { useCallback } from 'react'
import { api } from '../services/api'
import { saveWorkspaceFile, WorkspaceSaveConflictError } from '../services/workspace'
import { useWorkspaceStore } from '../store/workspaceStore'
import { t } from '../i18n'
import { showDialog } from '../components/common/AppDialog'
import { showToast } from '../components/common/Toast'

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
      showToast(t('workspace.saved'), 'success')
      await afterSaved?.()
      return true
    } catch (err) {
      if (err instanceof WorkspaceSaveConflictError) {
        const reload = await showDialog({
          title: t('workspace.externalModifiedTitle'),
          message: template(t('workspace.externalModifiedMessage'), { path }),
          type: 'confirm',
          confirmLabel: t('workspace.reload'),
          cancelLabel: t('workspace.keepCurrentContent'),
        })
        if (!reload) {
          showToast(t('workspace.keptUnsavedContent'), 'info')
          return false
        }
        try {
          const fresh = await api.get<WorkspaceFileResponse>(`/workspace/file?path=${encodeURIComponent(path)}`)
          const content = fresh.content ?? (Array.isArray(fresh.lines) ? fresh.lines.join('\n') : '')
          useWorkspaceStore.setState((s) => {
            const current = s.openTabs[path]
            if (!current) return {}
            return {
              openTabs: {
                ...s.openTabs,
                [path]: {
                  ...current,
                  content,
                  hash: fresh.hash,
                  saved: true,
                  metadata: {
                    size: fresh.size,
                    lineCount: fresh.line_count,
                    truncated: fresh.truncated,
                    canEdit: fresh.can_edit,
                    editBlockedReason: fresh.edit_blocked_reason,
                    redacted: fresh.redacted,
                  },
                },
              },
            }
          })
          showToast(t('workspace.reloadedExternalVersion'), 'success')
        } catch {
          showToast(t('workspace.reloadFailed'), 'error')
        }
        return false
      }
      showToast(err instanceof Error ? err.message : t('workspace.saveFailed'), 'error')
      return false
    }
  }, [afterSaved])
}

function template(value: string, replacements: Record<string, string>) {
  return Object.entries(replacements).reduce((text, [key, replacement]) => text.replace(`{${key}}`, replacement), value)
}
