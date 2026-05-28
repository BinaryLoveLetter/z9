import { readFile } from 'node:fs/promises'
import { resolve } from 'node:path'

const files = {
  store: resolve('src/store/sessionStore.ts'),
  requestRunner: resolve('src/components/chat/composer/requestRunner.ts'),
  agentsThreads: resolve('src/components/inspector/agents/useAgentsThreads.ts'),
  githubReviewTasks: resolve('src/components/inspector/agents/useGitHubReviewTasks.ts'),
}

async function main() {
  const store = await readFile(files.store, 'utf8')
  const requestRunner = await readFile(files.requestRunner, 'utf8')
  const agentsThreads = await readFile(files.agentsThreads, 'utf8')
  const githubReviewTasks = await readFile(files.githubReviewTasks, 'utf8')

  assertIncludes(store, "const CURRENT_SESSION_KEY = 'alaric-current-session'", 'session store uses a stable localStorage key')
  assertIncludes(store, 'currentSessionId: readStoredSessionId()', 'session store restores current session id on startup')
  assertIncludes(store, 'writeString(CURRENT_SESSION_KEY, id || \'\')', 'session store persists selected session changes')
  assertIncludes(store, 'currentSessionStillExists', 'session list load validates the restored session id')
  assertIncludes(store, 'rememberCurrentSession: (id) =>', 'session store exposes non-clearing session persistence')

  assertIncludes(requestRunner, 'rememberCurrentSession(sessionId)', 'composer start response persists the returned session id')
  assertIncludes(agentsThreads, 'rememberCurrentSession(resp.session_id)', 'agent run response persists the returned session id')
  assertIncludes(githubReviewTasks, 'rememberCurrentSession(sessionId)', 'GitHub review task response persists the returned session id')
  assertNotIncludes(requestRunner, 'setCurrentSession(sessionId)', 'composer start must not clear in-flight messages when remembering session id')
  assertNotIncludes(githubReviewTasks, 'currentSessionId: sessionId', 'GitHub review task must not bypass session persistence')

  console.log('smoke:session-restore:ok')
}

function assertIncludes(source, expected, message) {
  if (!source.includes(expected)) {
    throw new Error(`${message}: missing ${expected}`)
  }
}

function assertNotIncludes(source, forbidden, message) {
  if (source.includes(forbidden)) {
    throw new Error(`${message}: found ${forbidden}`)
  }
}

main().catch((error) => {
  console.error(error instanceof Error ? error.message : String(error))
  process.exit(1)
})
