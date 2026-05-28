import { readFile } from 'node:fs/promises'
import { resolve } from 'node:path'

const sourcePath = resolve('src/hooks/useWorkspaceSave.ts')

async function main() {
  const source = await readFile(sourcePath, 'utf8')
  assertIncludes(source, 'lines?: string[]', 'WorkspaceFileResponse exposes lines fallback')
  assertIncludes(
    source,
    "const content = fresh.content ?? (Array.isArray(fresh.lines) ? fresh.lines.join('\\n') : '')",
    'conflict reload preserves line-only file responses',
  )
  assertIncludes(source, '[path]: { ...current, content, hash: fresh.hash, saved: true }', 'reloaded content is stored in the tab')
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
