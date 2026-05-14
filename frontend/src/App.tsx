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
import { useKeyboardShortcuts } from './hooks/useKeyboard'
import ErrorBoundary from './components/common/ErrorBoundary'

export default function App() {
  const theme = useSettingsStore((s) => s.theme)

  useEffect(() => {
    document.documentElement.className = theme
  }, [theme])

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
      <StatusBar />
      <TerminalPanel />
      <CommandCenter />
      <KeyboardHelp />
      <ToastContainer />
    </>
  )
}
