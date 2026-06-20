import { Component, type ReactNode } from 'react'

interface Props { children: ReactNode }
interface State { hasError: boolean; error: Error | null }

export default class ErrorBoundary extends Component<Props, State> {
  state: State = { hasError: false, error: null }

  static getDerivedStateFromError(error: Error): State {
    return { hasError: true, error }
  }

  componentDidCatch(error: Error, info: React.ErrorInfo) {
    console.error('[ErrorBoundary]', error, info.componentStack)
  }

  render() {
    if (this.state.hasError) {
      return (
        <div className="flex items-center justify-center h-full p-8" style={{ background: 'var(--bg)', color: 'var(--text)' }}>
          <div className="text-center max-w-md">
            <div className="text-lg font-bold mb-2">Something went wrong</div>
            <div className="text-xs mb-4" style={{ color: 'var(--text2)' }}>
              {this.state.error?.message || 'Unknown error'}
            </div>
            <button
              type="button"
              className="px-4 py-1.5 rounded text-sm font-medium"
              style={{ background: 'var(--accent)', color: '#fff' }}
              onClick={() => this.setState({ hasError: false, error: null })}
            >
              Try again
            </button>
          </div>
        </div>
      )
    }
    return this.props.children
  }
}
