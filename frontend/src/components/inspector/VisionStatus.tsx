import { useEffect, useRef, useState } from 'react'
import { Camera, Eye, Loader2 } from 'lucide-react'
import { api } from '../../services/api'
import { KeyValue, Section } from './healthCommon'
import type { ModelRuntimeStatus, VisionAnalyzeResponse, VisionStatus } from './healthTypes'
import { useTranslation } from '../../i18n'

export default function VisionPanel({ vision, modelRuntime }: { vision: VisionStatus; modelRuntime?: ModelRuntimeStatus }) {
  const { t } = useTranslation()
  const defaultPrompt = t('vision.defaultPrompt')
  const previousDefaultPrompt = useRef(defaultPrompt)
  const [url, setURL] = useState('')
  const [prompt, setPrompt] = useState(defaultPrompt)
  const [running, setRunning] = useState(false)
  const [result, setResult] = useState<VisionAnalyzeResponse | null>(null)
  const [error, setError] = useState('')
  const active = vision.enabled && (vision.native_vision || vision.adapter_vision || vision.supports_images)
  const modeLabel = vision.adapter_vision ? 'adapter' : vision.native_vision ? 'native' : vision.local_fallback ? 'fallback' : vision.mode || 'unknown'
  const color = active ? 'var(--green)' : vision.local_fallback ? 'var(--orange)' : 'var(--text2)'
  const target = [vision.provider, vision.model].filter(Boolean).join(' / ') || t('vision.notConfigured')
  const nativeImageLabel = modelRuntime?.supports_attachments ? t('vision.supportsImages') : t('vision.textOnlyModel')
  const nativeImageColor = modelRuntime?.supports_attachments ? 'var(--green)' : 'var(--orange)'
  const canRun = url.trim().length > 0 && !running

  useEffect(() => {
    setPrompt((current) => current === previousDefaultPrompt.current ? defaultPrompt : current)
    previousDefaultPrompt.current = defaultPrompt
  }, [defaultPrompt])

  const analyze = async () => {
    const targetURL = url.trim()
    if (!targetURL) return
    setRunning(true)
    setError('')
    setResult(null)
    try {
      const response = await api.post<VisionAnalyzeResponse>('/vision/analyze', {
        url: targetURL,
        prompt,
        detail: vision.adapter_vision ? 'high' : 'auto',
      })
      setResult(response)
    } catch (err) {
      setError(err instanceof Error ? err.message : t('vision.analyzeFailed'))
    } finally {
      setRunning(false)
    }
  }

  return (
    <Section title={t('vision.title')} icon={<Eye size={12} />}>
      <div className="rounded p-2 space-y-1" style={{ background: 'var(--bg3)' }}>
        <KeyValue label={t('vision.mode')} value={modeLabel} valueColor={color} />
        <KeyValue label={t('vision.provider')} value={target} />
        <KeyValue label={t('vision.chatImages')} value={nativeImageLabel} valueColor={nativeImageColor} />
        <div style={{ color: 'var(--text2)', fontSize: 11 }}>{vision.status || t('vision.unavailable')}</div>
        <div className="pt-1 space-y-1">
          <input
            value={url}
            onChange={(e) => setURL(e.target.value)}
            placeholder="https://example.com"
            aria-label={t('vision.imageUrl')}
            className="w-full px-2 py-1.5 rounded text-xs border-none outline-none"
            style={{ background: 'var(--bg)', color: 'var(--text)' }}
          />
          <div className="flex gap-1.5">
            <input
              value={prompt}
              onChange={(e) => setPrompt(e.target.value)}
              aria-label={t('vision.prompt')}
              className="flex-1 px-2 py-1.5 rounded text-xs border-none outline-none"
              style={{ background: 'var(--bg)', color: 'var(--text)' }}
            />
            <button
              type="button"
              onClick={analyze}
              disabled={!canRun}
              title={t('vision.analyzeScreenshot')}
              aria-label={t('vision.analyzeScreenshot')}
              aria-busy={running}
              className="p-1.5 rounded transition-opacity disabled:opacity-40"
              style={{ background: 'var(--accent)', color: '#fff' }}
            >
              {running ? <Loader2 size={13} className="animate-spin" /> : <Camera size={13} />}
            </button>
          </div>
        </div>
        {error && <div style={{ color: 'var(--red)', fontSize: '11px' }}>{error}</div>}
        {result?.vision && (
          <div className="rounded p-2 space-y-1" style={{ background: 'var(--bg)' }}>
            <KeyValue label={t('vision.resultMode')} value={result.vision.mode} />
            <div style={{ color: 'var(--text)', fontSize: '11px', whiteSpace: 'pre-wrap' }}>{result.vision.summary || result.content}</div>
            {result.vision.risk_flags && result.vision.risk_flags.length > 0 && (
              <div style={{ color: 'var(--orange)', fontSize: '11px' }}>{result.vision.risk_flags.join('、')}</div>
            )}
          </div>
        )}
      </div>
    </Section>
  )
}
