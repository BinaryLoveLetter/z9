import { useCallback, useState } from 'react'
import { api } from '../../services/api'
import { dispatchToast } from '../../utils/template'
import type { Translate } from './runDetailsTypes'

// useGitRollback 提供一键回滚工作区改动的能力。
// 成功后派发 alaric-refresh-changes 事件，通知 Changes 面板刷新。
export function useGitRollback(t: Translate) {
  const [rolling, setRolling] = useState(false)

  const rollback = useCallback(async (files: string[], sessionId: string, runId: string) => {
    if (files.length === 0) return
    if (!confirm(t('changes.rollbackConfirm', '确定要回滚这些文件的工作区改动吗？'))) return
    setRolling(true)
    try {
      await api.post('/git/rollback', { files, session_id: sessionId, run_id: runId })
      dispatchToast(t('changes.rollbackSuccess', '回滚成功'))
      window.dispatchEvent(new CustomEvent('alaric-refresh-changes'))
    } catch (err) {
      // api.post 已通过 dispatchToast 上报错误消息
      console.warn('[useGitRollback] 回滚失败', err)
    } finally {
      setRolling(false)
    }
  }, [t])

  return { rollback, rolling }
}