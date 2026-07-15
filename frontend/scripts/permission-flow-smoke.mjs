import { readFile } from 'node:fs/promises'
import { resolve } from 'node:path'

const files = {
  source: resolve('src/components/chat/composer/streamEvents.ts'),
  en: resolve('src/i18n/en.json'),
  zh: resolve('src/i18n/zh.json'),
}

const permissionTranslationKeys = [
  'stream.permissionTitle',
  'stream.permissionAllowOnce',
  'stream.permissionDeny',
  'stream.permissionAllowSession',
  'stream.permissionApproved',
  'stream.permissionApprovedSession',
  'stream.permissionDenied',
  'stream.permissionMissing',
  'stream.permissionFailed',
]

async function main() {
  const source = await readFile(files.source, 'utf8')
  const translations = {
    en: JSON.parse(await readFile(files.en, 'utf8')),
    zh: JSON.parse(await readFile(files.zh, 'utf8')),
  }

  assertIncludes(source, "import { t as i18n } from '../../../i18n'", 'stream handler uses the shared i18n contract')
  assertIncludes(source, "import { showDialog } from '../../common/AppDialog'", 'stream handler can show permission dialogs')
  assertIncludes(source, "case 'permission':", 'stream handler handles permission events')
  assertIncludes(source, "case 'permission_resolved':", 'stream handler shows permission resolution feedback')
  assertIncludes(source, "if (!requestID || !permissionID)", 'permission request rejects missing backend identifiers')
  assertIncludes(source, "await api.post('/permission', { request_id: requestID, permission_id: permissionID, action })", 'permission decision preserves backend identifiers and the selected action')
  assertIncludes(source, "let action = 'deny'", 'dismissal and cancellation default to deny')
  assertIncludes(source, "if (result === 'confirm') action = 'allow'", 'primary choice maps to one-time approval')
  assertIncludes(source, "else if (result === 'third') action = 'allow_session'", 'third choice maps to session approval')
  assertIncludes(source, "confirmLabel: i18n('stream.permissionAllowOnce'", 'one-time approval label is translated')
  assertIncludes(source, "cancelLabel: i18n('stream.permissionDeny'", 'denial label is translated')
  assertIncludes(source, "thirdLabel: i18n('stream.permissionAllowSession'", 'session approval label is translated')
  assertIncludes(source, "const allowed = payload.allowed === true || action === 'allow' || action === 'allow_session'", 'resolved permission events treat both approval actions as allowed')
  assertIncludes(source, "if (action === 'allow') msg = `${i18n('stream.permissionApproved')}${toolName}`", 'one-time approval produces translated feedback')
  assertIncludes(source, "else if (action === 'allow_session') msg = `${i18n('stream.permissionApprovedSession'", 'session approval produces distinct translated feedback')
  assertIncludes(source, "else msg = `${i18n('stream.permissionDenied')}${toolName}`", 'denial produces translated feedback')
  assertIncludes(source, 'formatPermissionMessage(payload)', 'permission dialog includes permission context')
  assertTranslationKeys(translations, permissionTranslationKeys)
  assertDistinctDecisionLabels(translations)
  console.log('smoke:permission-flow:ok')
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

function assertDistinctDecisionLabels(translations) {
  const decisionKeys = [
    'stream.permissionAllowOnce',
    'stream.permissionDeny',
    'stream.permissionAllowSession',
  ]
  for (const [locale, messages] of Object.entries(translations)) {
    const labels = decisionKeys.map((key) => messages[key])
    if (new Set(labels).size !== decisionKeys.length) {
      throw new Error(`${locale} permission decisions must have three distinct labels`)
    }
  }
}

main().catch((error) => {
  console.error(error instanceof Error ? error.message : String(error))
  process.exit(1)
})
