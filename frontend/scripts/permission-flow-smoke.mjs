import { readFile } from 'node:fs/promises'
import { resolve } from 'node:path'

const sourcePath = resolve('src/components/chat/composer/streamEvents.ts')

async function main() {
  const source = await readFile(sourcePath, 'utf8')
  assertIncludes(source, "import { showDialog } from '../../common/AppDialog'", 'stream handler can show permission dialogs')
  assertIncludes(source, "case 'permission':", 'stream handler handles permission events')
  assertIncludes(source, "case 'permission_resolved':", 'stream handler shows permission resolution feedback')
  assertIncludes(source, "await api.post('/permission'", 'permission decision is posted back to the backend')
  assertIncludes(source, "action = approved ? 'allow' : 'deny'", 'permission dialog maps user choice to allow or deny')
  assertIncludes(source, "confirmLabel: '允许一次'", 'permission dialog makes one-time approval explicit')
  assertIncludes(source, "cancelLabel: '拒绝'", 'permission dialog makes denial explicit')
  assertIncludes(source, 'formatPermissionMessage(payload)', 'permission dialog includes permission context')
  console.log('smoke:permission-flow:ok')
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
