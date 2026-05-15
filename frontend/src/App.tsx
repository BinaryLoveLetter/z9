import { useEffect } from 'react'
import { useSettingsStore } from './store/settingsStore'
import Header from './components/layout/Header'
import Sidebar from './components/layout/Sidebar'
import ChatView from './components/chat/ChatView'
import Inspector from './components/layout/Inspector'
import StatusBar from './components/layout/StatusBar'
import CommandCenter from './components/common/CommandCenter'
import KeyboardHelp from './components/common/KeyboardHelp'
import TerminalPanel from './components/terminal/TerminalPanel'
import ToastContainer from './components/common/Toast'
import AchievementNotification from './components/common/AchievementNotification'
import AppDialogContainer from './components/common/AppDialog'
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

  useEffect(() => {
    document.documentElement.className = theme
  }, [theme])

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
          <Sidebar />
          <ChatView />
          <Inspector />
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
      <StatusBar />
      <TerminalPanel />
      <CommandCenter />
      <KeyboardHelp />
      <ToastContainer />
      <AchievementNotification />
      <AppDialogContainer />
    </>
  )
}
