import { Terminal } from 'lucide-react'
import type { AutocompleteMode, FileMention, PendingAutocomplete, SlashCommand } from './types'

interface AutocompleteDropdownProps {
  mode: AutocompleteMode
  index: number
  query: string
  files: FileMention[]
  commands: SlashCommand[]
  onSelect: (next: PendingAutocomplete) => void
}

export default function AutocompleteDropdown({ mode, index, query, files, commands, onSelect }: AutocompleteDropdownProps) {
  return (
    <div role="listbox" className="mx-2 mb-0 rounded-lg overflow-hidden border shadow-lg"
      style={{ background: 'var(--bg2)', borderColor: 'var(--border)', maxHeight: 260, overflowY: 'auto' }}>
      {mode === 'file' && files.map((f, i) => (
        <button
          key={f.path}
          type="button"
          role="option"
          aria-selected={i === index}
          onMouseDown={(e) => { e.preventDefault(); onSelect({ text: f.path, trigger: '@', id: Date.now() }) }}
          className="w-full flex items-center gap-2 px-3 py-2 text-left text-xs transition-colors"
          style={{
            background: i === index ? 'var(--bg3)' : 'transparent',
            color: i === index ? 'var(--text)' : 'var(--text2)',
          }}>
          <span style={{ color: f.isDir ? 'var(--accent)' : 'var(--text2)', fontSize: '11px' }}>
            {f.isDir ? '[dir]' : '[file]'}
          </span>
          <span className="font-mono truncate" style={{ color: 'var(--text)' }}>@{f.path}</span>
          <span className="ml-auto text-xs opacity-40" style={{ fontSize: '9px' }}>
            {f.isDir ? 'directory' : 'file'}
          </span>
        </button>
      ))}
      {mode === 'file' && query.includes('#') && (
        <div className="px-3 py-1.5 text-xs" style={{ color: 'var(--text2)', fontSize: '10px', background: 'var(--bg3)' }}>
          Line reference: <code style={{ color: 'var(--accent)' }}>@file#L10-20</code>, for example <code style={{ color: 'var(--accent)' }}>@{files[0]?.path}#L10</code>
        </div>
      )}
      {mode === 'slash' && commands.map((cmd, i) => (
        <button
          key={cmd.name}
          type="button"
          role="option"
          aria-selected={i === index}
          onMouseDown={(e) => { e.preventDefault(); onSelect({ text: cmd.name, trigger: '/', id: Date.now() }) }}
          className="w-full flex items-center gap-2 px-3 py-2 text-left text-xs transition-colors"
          style={{
            background: i === index ? 'var(--bg3)' : 'transparent',
            color: i === index ? 'var(--text)' : 'var(--text2)',
          }}>
          <Terminal size={10} style={{ color: 'var(--accent)', flexShrink: 0 }} />
          <span className="font-mono font-bold" style={{ color: 'var(--text)' }}>/{cmd.name}</span>
          {cmd.argument_hint && (
            <span style={{ color: 'var(--text2)', opacity: 0.6, fontSize: '10px' }}>{cmd.argument_hint}</span>
          )}
          <span className="flex-1" />
          <span className="truncate max-w-[140px]" style={{ fontSize: '10px', opacity: 0.5 }}>
            {cmd.description}
          </span>
        </button>
      ))}
      <div className="px-3 py-1 text-xs flex items-center gap-3" style={{ color: 'var(--text2)', fontSize: '9px', background: 'var(--bg2)', borderTop: '1px solid var(--border)' }}>
        <span>Up/Down</span><span>Enter/Tab</span><span>Esc</span>
        <span className="ml-auto">{mode === 'file' ? `files (${files.length})` : `commands (${commands.length})`}</span>
      </div>
    </div>
  )
}
