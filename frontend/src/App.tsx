import { useEffect } from 'react'
import { useSettingsStore } from './store/settingsStore'
import Header from './components/layout/Header'
import LeftTree from './components/layout/LeftTree'
import ChatView from './components/chat/ChatView'
import RightContext from './components/layout/RightContext'
import StatusBar from './components/layout/StatusBar'
import CommandCenter from './components/common/CommandCenter'
import KeyboardHelp from './components/common/KeyboardHelp'
import TerminalPanel from './components/terminal/TerminalPanel'
import ToastContainer from './components/common/Toast'
import AchievementNotification from './components/common/AchievementNotification'
import AppDialogContainer from './components/common/AppDialog'
import OnboardingWizard from './components/chat/OnboardingWizard'
import { useKeyboardShortcuts } from './hooks/useKeyboard'
import ErrorBoundary from './components/common/ErrorBoundary'

export default function App() {
  const theme = useSettingsStore((s) => s.theme)
  const loadFromServer = useSettingsStore((s) => s.loadFromServer)
  const setIsMobile = useSettingsStore((s) => s.setIsMobile)
  const isMobile = useSettingsStore((s) => s.isMobile)
  const mobileSidebarOpen = useSettingsStore((s) => s.mobileSidebarOpen)
  const mobileInspectorOpen = useSettingsStore((s) => s.mobileInspectorOpen)
  const setMobileSidebarOpen = useSettingsStore((s) => s.setMobileSidebarOpen)
  const setMobileInspectorOpen = useSettingsStore((s) => s.setMobileInspectorOpen)
  const zenMode = useSettingsStore((s) => s.zenMode)
  const workbenchEnabled = useSettingsStore((s) => s.workbenchEnabled)
  const leftPanelVisible = useSettingsStore((s) => s.leftPanelVisible)
  const rightPanelVisible = useSettingsStore((s) => s.rightPanelVisible)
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

  // Load settings from server file on mount + auto-refresh every 30s
  useEffect(() => {
    loadFromServer()
    const timer = setInterval(loadFromServer, 30000)
    return () => clearInterval(timer)
  }, [loadFromServer])

  // Detect mobile viewport
  useEffect(() => {
    const mq = window.matchMedia('(max-width: 768px)')
    setIsMobile(mq.matches)
    const handler = (e: MediaQueryListEvent) => setIsMobile(e.matches)
    mq.addEventListener('change', handler)
    return () => mq.removeEventListener('change', handler)
  }, [setIsMobile])

  useKeyboardShortcuts()

  return (
    <>
      <Header />
      <ErrorBoundary>
        <div className="flex flex-1 overflow-hidden">
          {!isMobile && !zenMode && workbenchEnabled && leftPanelVisible && <LeftTree />}
          {!isMobile && !zenMode && workbenchEnabled && leftPanelVisible && (
            <div className="w-0.5 cursor-col-resize hover:bg-[var(--accent)] transition-colors shrink-0" style={{ background: 'var(--border)' }} />
          )}
          <ChatView />
          {!isMobile && !zenMode && workbenchEnabled && rightPanelVisible && (
            <div className="w-0.5 cursor-col-resize hover:bg-[var(--accent)] transition-colors shrink-0" style={{ background: 'var(--border)' }} />
          )}
          {!isMobile && !zenMode && workbenchEnabled && rightPanelVisible && <RightContext />}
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
      {isMobile && !zenMode && mobileSidebarOpen && (
        <div className="mobile-panel left open flex h-full">
          <LeftTree />
        </div>
      )}
      {isMobile && !zenMode && mobileInspectorOpen && (
        <div className="mobile-panel right open flex h-full">
          <RightContext />
        </div>
      )}
      {!zenMode && <StatusBar />}
      <TerminalPanel />
      <CommandCenter />
      <KeyboardHelp />
      <ToastContainer />
      <AchievementNotification />
      <AppDialogContainer />
      <OnboardingWizard />
    </>
  )
}
