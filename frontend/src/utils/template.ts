/**
 * 模板字符串替换：将 `{key}` 占位符替换为对应值
 */
export function template(value: string, replacements: Record<string, string>): string {
  return Object.entries(replacements).reduce(
    (text, [key, replacement]) => text.replace(`{${key}}`, replacement),
    value,
  )
}

/**
 * 通用 HTTP 错误关键词列表，这些错误消息不应覆盖翻译后的默认消息
 */
const genericErrorKeywords = ['unauthorized', 'method not allowed', 'not found', 'forbidden']

/**
 * 从 HTTP 响应文本中提取错误消息
 * 优先使用 JSON body 中的 error 字段，但通用错误消息不会覆盖翻译后的默认消息
 */
export function extractErrorMessage(text: string, defaultMsg: string): string {
  try {
    const data = JSON.parse(text)
    if (data && typeof data === 'object' && typeof data.error === 'string' && data.error) {
      if (!genericErrorKeywords.includes(data.error.toLowerCase())) {
        return data.error
      }
    }
  } catch { /* 非 JSON 格式，使用默认消息 */ }
  return defaultMsg
}

/**
 * 派发 toast 通知事件
 */
export function dispatchToast(message: string): void {
  try {
    document.dispatchEvent(new CustomEvent('alaric-toast', { detail: message }))
  } catch { /* ignore */ }
}
