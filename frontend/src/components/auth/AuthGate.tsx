import { useEffect, useState } from 'react'
import { Lock } from 'lucide-react'
import { loginAuthSession } from '../../services/auth'
import { useTranslation } from '../../i18n'

interface AuthGateProps {
  children: React.ReactNode
}

export default function AuthGate({ children }: AuthGateProps) {
  const { t } = useTranslation()
  const [checking, setChecking] = useState(true)
  const [authed, setAuthed] = useState(false)
  const [token, setToken] = useState('')
  const [error, setError] = useState('')

  useEffect(() => {
    fetch('/api/status', { credentials: 'same-origin' })
      .then((res) => setAuthed(res.ok))
      .catch(() => setAuthed(false))
      .finally(() => setChecking(false))
  }, [])

  useEffect(() => {
    const handler = () => {
      setAuthed(false)
      setToken('')
      setError('')
    }
    document.addEventListener('alaric-auth-logout', handler)
    return () => document.removeEventListener('alaric-auth-logout', handler)
  }, [])

  async function handleSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setError('')
    const ok = await loginAuthSession(token)
    if (ok) {
      setAuthed(true)
      setToken('')
      return
    }
    setError(t('auth.failed'))
  }

  if (checking) {
    return (
      <div className="flex flex-1 items-center justify-center" style={{ color: 'var(--text2)' }}>
        {t('auth.checking')}
      </div>
    )
  }

  if (authed) return <>{children}</>

  return (
    <div className="flex flex-1 items-center justify-center px-4" style={{ background: 'var(--bg)' }}>
      <form
        onSubmit={handleSubmit}
        className="w-full max-w-[360px] rounded-lg border p-5 shadow-xl"
        style={{ background: 'var(--bg2)', borderColor: 'var(--border)' }}
      >
        <div className="mb-4 flex items-center gap-2">
          <Lock size={16} style={{ color: 'var(--accent)' }} />
          <h1 className="text-sm font-semibold" style={{ color: 'var(--text)' }}>{t('auth.required')}</h1>
        </div>
        <input
          autoFocus
          type="password"
          aria-label={t('auth.tokenPlaceholder')}
          value={token}
          onChange={(e) => setToken(e.target.value)}
          className="mb-3 w-full rounded-md border px-3 py-2 text-sm outline-none"
          style={{ background: 'var(--bg)', borderColor: 'var(--border)', color: 'var(--text)' }}
          placeholder={t('auth.tokenPlaceholder')}
          aria-invalid={!!error}
          aria-describedby={error ? 'auth-error' : undefined}
        />
        {error && <div id="auth-error" role="status" className="mb-3 text-xs" style={{ color: 'var(--red)' }}>{error}</div>}
        <button
          type="submit"
          className="w-full rounded-md px-3 py-2 text-sm font-medium transition-opacity hover:opacity-90"
          style={{ background: 'var(--accent)', color: '#fff' }}
        >
          {t('auth.login')}
        </button>
      </form>
    </div>
  )
}
