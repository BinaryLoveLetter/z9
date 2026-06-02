import { readFile } from 'node:fs/promises'
import { resolve } from 'node:path'

const sourcePath = resolve('src/hooks/useWorkspaceSave.ts')
const editorPath = resolve('src/components/editor/MonacoEditor.tsx')
const storePath = resolve('src/store/workspaceStore.ts')

async function main() {
  const source = await readFile(sourcePath, 'utf8')
  const editor = await readFile(editorPath, 'utf8')
  const store = await readFile(storePath, 'utf8')
  assertIncludes(source, 'lines?: string[]', 'WorkspaceFileResponse exposes lines fallback')
  assertIncludes(
    source,
    "const content = fresh.content ?? (Array.isArray(fresh.lines) ? fresh.lines.join('\\n') : '')",
    'conflict reload preserves line-only file responses',
  )
  assertIncludes(source, '[path]: {', 'reloaded content is stored in the tab')
  assertIncludes(source, 'metadata: {', 'reloaded content stores file metadata')
  assertIncludes(store, 'metadata?: WorkspaceTabMetadata', 'workspace tabs preserve file metadata')
  assertIncludes(editor, 'shouldUseLightweightEditor', 'Monaco editor exposes lightweight editor guard')
  assertIncludes(editor, 'metadata.canEdit === false || metadata.truncated || metadata.redacted', 'blocked previews skip Monaco')
  console.log('smoke:workspace-save:ok')
}

function assertIncludes(source, expected, message) {
  if (!source.includes(expected)) {
    throw new Error(`${message}: missing ${expected}`)
  }
}

main().catch((error) => {
  console.error(error instanceof Error ? error.message : String(error))
  process.exit(1)
})
