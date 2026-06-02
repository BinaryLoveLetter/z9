import { readFile } from 'node:fs/promises'
import { resolve } from 'node:path'

const sourcePath = resolve('src/hooks/useWorkspaceSave.ts')
const editorPath = resolve('src/components/editor/MonacoEditor.tsx')
const storePath = resolve('src/store/workspaceStore.ts')
const eventsPath = resolve('src/components/inspector/EventsTab.tsx')
const runtimePath = resolve('src/components/inspector/RuntimeTab.tsx')
const appPath = resolve('src/App.tsx')
const ssePath = resolve('src/services/sse.ts')
const streamEventsPath = resolve('src/components/chat/composer/streamEvents.ts')
const messageListPath = resolve('src/components/chat/MessageList.tsx')
const markdownPath = resolve('src/components/common/Markdown.tsx')
const inputAreaPath = resolve('src/components/chat/InputArea.tsx')
const composerInputBarPath = resolve('src/components/chat/composer/ComposerInputBar.tsx')
const chatViewPath = resolve('src/components/chat/ChatView.tsx')
const sessionTabsPath = resolve('src/components/chat/SessionTabs.tsx')
const onboardingPath = resolve('src/components/chat/OnboardingWizard.tsx')
const taskLauncherPath = resolve('src/components/chat/TaskLauncher.tsx')

async function main() {
  const source = await readFile(sourcePath, 'utf8')
  const editor = await readFile(editorPath, 'utf8')
  const store = await readFile(storePath, 'utf8')
  const events = await readFile(eventsPath, 'utf8')
  const runtime = await readFile(runtimePath, 'utf8')
  const app = await readFile(appPath, 'utf8')
  const sse = await readFile(ssePath, 'utf8')
  const streamEvents = await readFile(streamEventsPath, 'utf8')
  const messageList = await readFile(messageListPath, 'utf8')
  const markdown = await readFile(markdownPath, 'utf8')
  const inputArea = await readFile(inputAreaPath, 'utf8')
  const composerInputBar = await readFile(composerInputBarPath, 'utf8')
  const chatView = await readFile(chatViewPath, 'utf8')
  const sessionTabs = await readFile(sessionTabsPath, 'utf8')
  const onboarding = await readFile(onboardingPath, 'utf8')
  const taskLauncher = await readFile(taskLauncherPath, 'utf8')
  assertIncludes(source, 'lines?: string[]', 'WorkspaceFileResponse exposes lines fallback')
  assertIncludes(
    source,
    "const content = fresh.content ?? (Array.isArray(fresh.lines) ? fresh.lines.join('\\n') : '')",
    'conflict reload preserves line-only file responses',
  )
  assertIncludes(source, '[path]: {', 'reloaded content is stored in the tab')
  assertIncludes(source, 'metadata: {', 'reloaded content stores file metadata')
  assertIncludes(store, 'metadata?: WorkspaceTabMetadata', 'workspace tabs preserve file metadata')
  assertIncludes(store, 'WORKSPACE_OPEN_TAB_LIMIT = 12', 'workspace tabs have count limit')
  assertIncludes(store, 'WORKSPACE_OPEN_TAB_CONTENT_LIMIT = 512 * 1024', 'workspace tabs have content size limit')
  assertIncludes(store, 'pruneWorkspaceTabs(nextTabs, filename)', 'opening files prunes saved tabs')
  assertIncludes(editor, 'shouldUseLightweightEditor', 'Monaco editor exposes lightweight editor guard')
  assertIncludes(editor, 'metadata.canEdit === false || metadata.truncated || metadata.redacted', 'blocked previews skip Monaco')
  assertIncludes(app, 'shouldRunForegroundRefresh()', 'settings refresh skips hidden pages')
  assertIncludes(events, 'shouldRunForegroundRefresh()', 'events polling skips hidden pages')
  assertIncludes(runtime, 'shouldRunForegroundRefresh()', 'runtime polling skips hidden pages')
  assertIncludes(sse, 'createStreamLifecycleHandle', 'SSE fallback exposes lifecycle handle')
  assertIncludes(sse, 'pollHandle?.stop()', 'replacing stream fallback stops previous poll')
  assertIncludes(sse, 'if (retryTimer) clearTimeout(retryTimer)', 'poll fallback stop clears retry timeout')
  assertIncludes(streamEvents, 'STREAM_FLUSH_INTERVAL_MS = 100', 'stream deltas use bounded flush interval')
  assertIncludes(streamEvents, 'STREAM_FLUSH_CHAR_LIMIT = 2048', 'stream deltas flush large batches eagerly')
  assertIncludes(messageList, 'const MessageBlock = memo(', 'message rows keep a memo render boundary')
  assertIncludes(messageList, 'prev.msg === next.msg', 'message memo comparator keys off stable message objects')
  assertIncludes(markdown, 'const MARKDOWN_COMPONENTS', 'markdown renderer uses a stable components map')
  assertIncludes(markdown, 'export default memo(MarkdownRenderer)', 'markdown renderer skips unchanged content')
  assertIncludes(markdown, 'MAX_RENDERED_CODE_LINES = 400', 'long code blocks have a bounded default render')
  assertIncludes(markdown, 'navigator.clipboard.writeText(code)', 'long code block copy keeps the full source')
  assertIncludes(inputArea, 'useChatStore((s) => s.messages.length)', 'input area only subscribes to message count')
  assertIncludes(composerInputBar, 'const AttachmentPreview = memo(', 'attachment previews keep a memo render boundary')
  assertIncludes(chatView, 'scrollFrameRef', 'chat auto-scroll batches DOM scroll work')
  assertIncludes(chatView, "behavior: running || !countChanged ? 'auto' : 'smooth'", 'streaming scroll avoids repeated smooth animation')
  assertIncludes(sessionTabs, 'useChatStore((s) => s.messages.length)', 'session tabs only subscribe to message count')
  assertIncludes(sessionTabs, 'export default memo(SessionTabs)', 'session tabs skip parent-only rerenders')
  assertIncludes(sessionTabs, 'const recent = useMemo(', 'session tabs memoize recent sessions')
  assertIncludes(onboarding, 'useChatStore((s) => s.messages.length)', 'onboarding only subscribes to message count')
  assertIncludes(taskLauncher, 'const templates = useMemo(', 'task launcher memoizes translated templates')
  assertIncludes(taskLauncher, 'const TaskLauncherCard = memo(', 'task launcher cards keep a memo render boundary')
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
