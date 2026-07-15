import { lazy, Suspense, useEffect, useState } from 'react'
import { useSettingsStore } from './store/settingsStore'
import Header from './components/layout/Header'
import LeftTree from './components/layout/LeftTree'
import ChatView from './components/chat/ChatView'
import RightContext from './components/layout/RightContext'
import CollaborationContext from './components/layout/CollaborationContext'
import StatusBar from './components/layout/StatusBar'
import CommandCenter from './components/common/CommandCenter'
import KeyboardHelp from './components/common/KeyboardHelp'
import ToastContainer from './components/common/Toast'
import AchievementNotification from './components/common/AchievementNotification'
import AppDialogContainer from './components/common/AppDialog'
import OnboardingWizard from './components/chat/OnboardingWizard'
import { useKeyboardShortcuts } from './hooks/useKeyboard'
import ErrorBoundary from './components/common/ErrorBoundary'
import AuthGate from './components/auth/AuthGate'
import { onPageVisible, shouldRunForegroundRefresh } from './utils/visibility'
import { useChatStore } from './store/chatStore'
import { useSessionStore } from './store/sessionStore'

const TerminalPanel = lazy(() => import('./components/terminal/TerminalPanel'))

export default function App() {
  const theme = useSettingsStore((s) => s.theme)
  const themeAuto = useSettingsStore((s) => s.themeAuto)
  const toggleTheme = useSettingsStore((s) => s.toggleTheme)

  useEffect(() => {
    document.documentElement.className = theme
  }, [theme])

  // Auto theme: follow system preference
  useEffect(() => {
    if (!themeAuto) return
    const mq = window.matchMedia('(prefers-color-scheme: dark)')
    const apply = () => {
      const systemTheme = mq.matches ? 'dark' : 'light'
      if (useSettingsStore.getState().theme !== systemTheme) {
        toggleTheme()
      }
    }
    apply()
    mq.addEventListener('change', apply)
    return () => mq.removeEventListener('change', apply)
  }, [themeAuto, toggleTheme])

  return (
    <AuthGate>
      <AuthenticatedApp />
    </AuthGate>
  )
}

function AuthenticatedApp() {
  const loadFromServer = useSettingsStore((s) => s.loadFromServer)
  const setIsMobile = useSettingsStore((s) => s.setIsMobile)
  const isMobile = useSettingsStore((s) => s.isMobile)
  const mobileSidebarOpen = useSettingsStore((s) => s.mobileSidebarOpen)
  const mobileInspectorOpen = useSettingsStore((s) => s.mobileInspectorOpen)
  const setMobileSidebarOpen = useSettingsStore((s) => s.setMobileSidebarOpen)
  const setMobileInspectorOpen = useSettingsStore((s) => s.setMobileInspectorOpen)
  const zenMode = useSettingsStore((s) => s.zenMode)
  const workbenchEnabled = useSettingsStore((s) => s.workbenchEnabled)
  const workMode = useSettingsStore((s) => s.workMode)
  const leftPanelVisible = useSettingsStore((s) => s.leftPanelVisible)
  const rightPanelVisible = useSettingsStore((s) => s.rightPanelVisible)
  const collaborationPanelVisible = useSettingsStore((s) => s.collaborationPanelVisible)
  const terminalVisible = useSettingsStore((s) => s.terminalVisible)
  const messageCount = useChatStore((s) => s.messages.length)
  const currentSessionId = useSessionStore((s) => s.currentSessionId)
  const [newSessionFocus, setNewSessionFocus] = useState(false)
  const hasConversation = messageCount > 0
  const isCollaboration = workMode === 'daily'
  const emptyFocusMode = !isMobile && !hasConversation && !currentSessionId && newSessionFocus
  const showLeftPanel = !zenMode && (isMobile ? mobileSidebarOpen : isCollaboration || (workbenchEnabled && leftPanelVisible))
  const showRightPanel = !zenMode && (isMobile
    ? mobileInspectorOpen
    : isCollaboration ? collaborationPanelVisible : workbenchEnabled && rightPanelVisible)

  // Load settings from server file on mount + auto-refresh every 30s
  useEffect(() => {
    loadFromServer()
    const timer = setInterval(() => {
      if (shouldRunForegroundRefresh()) void loadFromServer()
    }, 30000)
    const cleanupVisible = onPageVisible(() => { void loadFromServer() })
    return () => {
      clearInterval(timer)
      cleanupVisible()
    }
  }, [loadFromServer])

  useEffect(() => {
    if (!workbenchEnabled) return
    const preloadWorkbenchTabs = () => {
      void import('./components/inspector/WorkspaceTab')
        .then((module) => module.preloadWorkspaceTree())
        .catch(() => {})
      void import('./components/inspector/EventsTab').catch(() => {})
    }
    if ('requestIdleCallback' in window) {
      const idleId = window.requestIdleCallback(preloadWorkbenchTabs, { timeout: 800 })
      return () => window.cancelIdleCallback(idleId)
    }
    const timer = globalThis.setTimeout(preloadWorkbenchTabs, 200)
    return () => globalThis.clearTimeout(timer)
  }, [workbenchEnabled])

  // Detect mobile viewport
  useEffect(() => {
    const mq = window.matchMedia('(max-width: 768px)')
    setIsMobile(mq.matches)
    const handler = (e: MediaQueryListEvent) => setIsMobile(e.matches)
    mq.addEventListener('change', handler)
    return () => mq.removeEventListener('change', handler)
  }, [setIsMobile])

  useKeyboardShortcuts()

  useEffect(() => {
    const enterNewSessionFocus = () => setNewSessionFocus(true)
    document.addEventListener('alaric-new-session', enterNewSessionFocus)
    return () => document.removeEventListener('alaric-new-session', enterNewSessionFocus)
  }, [])

  return (
    <ErrorBoundary>
    <>
      <Header />
      <ErrorBoundary>
        <div className={`app-main flex flex-1 overflow-hidden ${isCollaboration ? 'collaboration-layout' : 'coding-layout'}`}>
          {showLeftPanel && <LeftTree compact={isCollaboration || emptyFocusMode} />}
          {showLeftPanel && !isMobile && !emptyFocusMode && !isCollaboration && (
            <div className="w-0.5 cursor-col-resize hover:bg-[var(--accent)] transition-colors shrink-0" style={{ background: 'var(--border)' }} />
          )}
          <ChatView />
          {showRightPanel && !isMobile && (
            <div className="w-0.5 cursor-col-resize hover:bg-[var(--accent)] transition-colors shrink-0" style={{ background: 'var(--border)' }} />
          )}
          {showRightPanel && (isCollaboration ? <CollaborationContext /> : <RightContext />)}
        </div>
      </ErrorBoundary>
      {/* Mobile overlay */}
      {isMobile && (mobileSidebarOpen || mobileInspectorOpen) && (
        <div
          className={`mobile-overlay ${mobileSidebarOpen || mobileInspectorOpen ? 'open' : ''}`}
          onClick={() => {
            setMobileSidebarOpen(false)
            setMobileInspectorOpen(false)
          }}
        />
      )}
      {!zenMode && !isCollaboration && <StatusBar />}
      {terminalVisible && (
        <Suspense fallback={null}>
          <TerminalPanel />
        </Suspense>
      )}
      <CommandCenter />
      <KeyboardHelp />
      <ToastContainer />
      <AchievementNotification />
      <AppDialogContainer />
      <OnboardingWizard />
    </>
    </ErrorBoundary>
  )
}
