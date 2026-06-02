export function shouldRunForegroundRefresh(doc: Pick<Document, 'visibilityState'> | undefined = globalThis.document): boolean {
  return !doc || doc.visibilityState !== 'hidden'
}

export function onPageVisible(callback: () => void, doc: Pick<Document, 'addEventListener' | 'removeEventListener' | 'visibilityState'> | undefined = globalThis.document): () => void {
  if (!doc) return () => {}
  const handler = () => {
    if (shouldRunForegroundRefresh(doc)) callback()
  }
  doc.addEventListener('visibilitychange', handler)
  return () => doc.removeEventListener('visibilitychange', handler)
}
