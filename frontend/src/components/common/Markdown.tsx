import ReactMarkdown from 'react-markdown'
import rehypeHighlight from 'rehype-highlight'
import { memo, useMemo, useState } from 'react'
import { Check, Copy } from 'lucide-react'
import type { Components } from 'react-markdown'

export const MAX_RENDERED_CODE_LINES = 400

const REHYPE_PLUGINS = [rehypeHighlight]

const MARKDOWN_COMPONENTS: Components = {
  code({ className, children, ...props }) {
    const match = /language-(\w+)/.exec(className || '')
    const codeStr = String(children).replace(/\n$/, '')
    if (match) {
      return <CodeBlock lang={match[1]} code={codeStr} />
    }
    return (
      <code className="px-1 py-0.5 rounded text-xs" style={{ background: 'var(--bg3)', fontFamily: 'var(--font-mono)' }}
        {...props}>
        {children}
      </code>
    )
  },
  pre({ children }) {
    return <>{children}</>
  },
  h1({ children }) {
    return <h1 className="text-lg font-bold mt-3 mb-2" style={{ color: 'var(--text)' }}>{children}</h1>
  },
  h2({ children }) {
    return <h2 className="text-base font-bold mt-2 mb-1" style={{ color: 'var(--text)' }}>{children}</h2>
  },
  h3({ children }) {
    return <h3 className="text-sm font-bold mt-2 mb-1" style={{ color: 'var(--text)' }}>{children}</h3>
  },
  p({ children }) {
    return <p className="mb-1.5">{children}</p>
  },
  ul({ children }) {
    return <ul className="list-disc pl-5 mb-1.5 space-y-0.5">{children}</ul>
  },
  ol({ children }) {
    return <ol className="list-decimal pl-5 mb-1.5 space-y-0.5">{children}</ol>
  },
  blockquote({ children }) {
    return (
      <blockquote className="border-l-2 pl-3 my-1.5 italic" style={{ borderColor: 'var(--accent)', color: 'var(--text2)' }}>
        {children}
      </blockquote>
    )
  },
  strong({ children }) {
    return <strong style={{ color: 'var(--text)' }}>{children}</strong>
  },
  a({ href, children }) {
    return <a href={href} className="underline" style={{ color: 'var(--accent)' }} target="_blank" rel="noreferrer">{children}</a>
  },
}

function MarkdownRenderer({ content }: { content: string }) {
  const rendered = useMemo(() => (
    <ReactMarkdown rehypePlugins={REHYPE_PLUGINS} components={MARKDOWN_COMPONENTS}>
      {content}
    </ReactMarkdown>
  ), [content])

  return rendered
}

export default memo(MarkdownRenderer)

const CodeBlock = memo(function CodeBlock({ lang, code }: { lang: string; code: string }) {
  const [copied, setCopied] = useState(false)
  const [expanded, setExpanded] = useState(false)
  const codePreview = useMemo(() => summarizeCodeBlock(code, expanded), [code, expanded])
  const showLineNumbers = codePreview.totalLineCount > 2

  const copy = () => {
    navigator.clipboard.writeText(code)
    setCopied(true)
    setTimeout(() => setCopied(false), 2000)
  }

  return (
    <div className="rounded-lg my-2 overflow-hidden" style={{ background: 'var(--code-bg)', border: '1px solid var(--border)' }}>
      <div className="flex items-center justify-between px-3 py-1.5 text-xs" style={{ background: 'var(--code-header)', color: 'var(--text2)' }}>
        <span>{lang}</span>
        <div className="flex items-center gap-2">
          {codePreview.truncated && (
            <button
              type="button"
              aria-expanded={expanded}
              onClick={() => setExpanded((v) => !v)}
              className="transition-colors hover:opacity-80"
            >
              {expanded ? 'Collapse' : `${codePreview.visibleLineCount}/${codePreview.totalLineCount} lines`}
            </button>
          )}
          <button type="button" onClick={copy} className="flex items-center gap-1 transition-colors hover:opacity-80">
            {copied ? <Check size={12} /> : <Copy size={12} />}
            {copied ? 'Copied' : 'Copy'}
          </button>
        </div>
      </div>
      <div className="overflow-x-auto" style={{ display: 'flex' }}>
        {showLineNumbers && (
          <div className="py-3 pl-2 pr-1 text-right select-none shrink-0" style={{ fontFamily: 'var(--font-mono)', fontSize: '11px', color: 'var(--text2)', opacity: 0.5, lineHeight: '1.5' }}>
            {Array.from({ length: codePreview.visibleLineCount }, (_, i) => <div key={i}>{i + 1}</div>)}
          </div>
        )}
        <pre className="py-3 px-3 text-xs flex-1 min-w-0" style={{ fontFamily: 'var(--font-mono)', color: 'var(--text)', lineHeight: '1.5' }}>
          <code className={`language-${lang}`}>{codePreview.visibleCode}</code>
        </pre>
      </div>
    </div>
  )
})

function summarizeCodeBlock(code: string, expanded: boolean) {
  let totalLineCount = code.length > 0 ? 1 : 0
  let visibleLineCount = totalLineCount
  let visibleEnd = code.length

  for (let i = 0; i < code.length; i += 1) {
    if (code.charCodeAt(i) !== 10) continue
    totalLineCount += 1
    if (!expanded && totalLineCount === MAX_RENDERED_CODE_LINES + 1) {
      visibleEnd = i
      visibleLineCount = MAX_RENDERED_CODE_LINES
    }
  }

  const truncated = totalLineCount > MAX_RENDERED_CODE_LINES
  if (expanded || !truncated) {
    return { visibleCode: code, visibleLineCount: totalLineCount, totalLineCount, truncated }
  }
  return {
    visibleCode: code.slice(0, visibleEnd),
    visibleLineCount,
    totalLineCount,
    truncated,
  }
}
