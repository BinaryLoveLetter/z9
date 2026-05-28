import { readFile } from 'node:fs/promises'
import { resolve } from 'node:path'

const files = {
  requestRunner: resolve('src/components/chat/composer/requestRunner.ts'),
  sse: resolve('src/services/sse.ts'),
  submit: resolve('src/components/chat/composer/useComposerSubmit.ts'),
}

async function main() {
  const requestRunner = await readFile(files.requestRunner, 'utf8')
  const sse = await readFile(files.sse, 'utf8')
  const submit = await readFile(files.submit, 'utf8')

  assertIncludes(requestRunner, "if (!requestId) throw new Error('任务启动失败：缺少 request_id')", 'start response must reject missing request_id')
  assertIncludes(sse, "handler('error', { message })", 'polling fallback must notify stream handler on final failure')
  assertIncludes(sse, "const MAX_RETRIES = 3", 'polling fallback keeps bounded retries')
  assertIncludes(submit, "useChatStore.setState({ messages: msgs.slice(0, -1) })", 'start failure removes empty assistant placeholder')
  assertIncludes(submit, 'setRunning(false)', 'start failure clears running state')
  assertIncludes(submit, 'setStreaming(false)', 'start failure clears streaming state')
  assertIncludes(submit, 'setCurReq(null)', 'start failure clears current request id')

  console.log('smoke:failure-recovery:ok')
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
