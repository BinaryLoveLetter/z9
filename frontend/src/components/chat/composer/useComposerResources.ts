import { useEffect, useState } from 'react'
import { api } from '../../../services/api'
import type { FileMention, SlashCommand } from './types'

interface WorkspaceEntry {
  name: string
  path: string
  is_dir?: boolean
  type?: string
  children?: unknown[]
}

export function useComposerResources() {
  const [slashCommands, setSlashCommands] = useState<SlashCommand[]>([])
  const [fileList, setFileList] = useState<FileMention[]>([])

  useEffect(() => {
    api.get<{ commands?: SlashCommand[] }>('/status').then((data) => {
      if (data.commands) setSlashCommands(data.commands.filter((c) => c.type === 'slash' || c.type === 'prompt'))
    }).catch(() => {})

    api.get<{ entries?: WorkspaceEntry[] }>('/workspace/tree')
      .then((data) => {
        if (!data.entries) return
        const flat: FileMention[] = []
        const walk = (entries: WorkspaceEntry[]) => {
          for (const e of entries) {
            const isDir = e.is_dir ?? e.type === 'dir'
            flat.push({ name: e.name, path: e.path, isDir })
            if (e.children) walk(e.children as WorkspaceEntry[])
          }
        }
        walk(data.entries)
        setFileList(flat)
      }).catch(() => {})
  }, [])

  return { slashCommands, fileList }
}
