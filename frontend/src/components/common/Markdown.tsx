import ReactMarkdown from 'react-markdown'
import rehypeHighlight from 'rehype-highlight'
import { useState } from 'react'
import { Check, Copy } from 'lucide-react'

export default function MarkdownRenderer({ content }: { content: string }) {
  return (
    <ReactMarkdown
      rehypePlugins={[rehypeHighlight]}
      components={{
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
      }}
    >
      {content}
    </ReactMarkdown>
  )
}

function CodeBlock({ lang, code }: { lang: string; code: string }) {
  const [copied, setCopied] = useState(false)
  const lines = code.split('\n')
  const showLineNumbers = lines.length > 2

  const copy = () => {
    navigator.clipboard.writeText(code)
    setCopied(true)
    setTimeout(() => setCopied(false), 2000)
  }

  return (
    <div className="rounded-lg my-2 overflow-hidden" style={{ background: 'var(--code-bg)', border: '1px solid var(--border)' }}>
      <div className="flex items-center justify-between px-3 py-1.5 text-xs" style={{ background: 'var(--code-header)', color: 'var(--text2)' }}>
        <span>{lang}</span>
        <button onClick={copy} className="flex items-center gap-1 transition-colors hover:opacity-80">
          {copied ? <Check size={12} /> : <Copy size={12} />}
          {copied ? 'Copied' : 'Copy'}
        </button>
      </div>
      <div className="overflow-x-auto" style={{ display: 'flex' }}>
        {showLineNumbers && (
          <div className="py-3 pl-2 pr-1 text-right select-none shrink-0" style={{ fontFamily: 'var(--font-mono)', fontSize: '11px', color: 'var(--text2)', opacity: 0.5, lineHeight: '1.5' }}>
            {lines.map((_, i) => <div key={i}>{i + 1}</div>)}
          </div>
        )}
        <pre className="py-3 px-3 text-xs flex-1 min-w-0" style={{ fontFamily: 'var(--font-mono)', color: 'var(--text)', lineHeight: '1.5' }}>
          <code className={`language-${lang}`}>{code}</code>
        </pre>
      </div>
    </div>
  )
}
