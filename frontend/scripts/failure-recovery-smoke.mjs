import { readFile } from 'node:fs/promises'
import { resolve } from 'node:path'

const files = {
  requestRunner: resolve('src/components/chat/composer/requestRunner.ts'),
  sse: resolve('src/services/sse.ts'),
  submit: resolve('src/components/chat/composer/useComposerSubmit.ts'),
  en: resolve('src/i18n/en.json'),
  zh: resolve('src/i18n/zh.json'),
}

async function main() {
  const requestRunner = await readFile(files.requestRunner, 'utf8')
  const sse = await readFile(files.sse, 'utf8')
  const submit = await readFile(files.submit, 'utf8')
  const translations = {
    en: JSON.parse(await readFile(files.en, 'utf8')),
    zh: JSON.parse(await readFile(files.zh, 'utf8')),
  }

  assertIncludes(requestRunner, "import { t } from '../../../i18n'", 'request runner uses the shared i18n contract')
  assertIncludes(requestRunner, "if (!requestId) throw new Error(t('composer.taskStartFailed'))", 'start response must reject missing request_id with the translated error')
  assertIncludes(sse, "import { t } from '../i18n'", 'polling fallback uses the shared i18n contract')
  assertIncludes(sse, "handler('error', { message })", 'polling fallback must notify stream handler on final failure')
  assertIncludes(sse, "const MAX_RETRIES = 3", 'polling fallback keeps bounded retries')
  assertIncludes(sse, "const message = t('sse.reconnectFailed')", 'polling fallback exposes the translated terminal error')
  assertIncludes(submit, "useChatStore.setState({ messages: msgs.slice(0, -1) })", 'start failure removes empty assistant placeholder')
  assertIncludes(submit, "content: t('composer.requestFailed', { error: String(err) })", 'start failure exposes a translated request error')
  assertIncludes(submit, 'setRunning(false)', 'start failure clears running state')
  assertIncludes(submit, 'setStreaming(false)', 'start failure clears streaming state')
  assertIncludes(submit, 'setCurReq(null)', 'start failure clears current request id')
  assertTranslationKeys(translations, [
    'composer.taskStartFailed',
    'composer.requestFailed',
    'sse.reconnectFailed',
  ])

  console.log('smoke:failure-recovery:ok')
}

function assertIncludes(source, expected, message) {
  if (!source.includes(expected)) {
    throw new Error(`${message}: missing ${expected}`)
  }
}

function assertTranslationKeys(translations, keys) {
  for (const [locale, messages] of Object.entries(translations)) {
    for (const key of keys) {
      if (typeof messages[key] !== 'string' || messages[key].trim() === '') {
        throw new Error(`${locale} translation must define ${key}`)
      }
    }
  }
}

main().catch((error) => {
  console.error(error instanceof Error ? error.message : String(error))
  process.exit(1)
})
