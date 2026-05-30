import zh from './zh.json'
import en from './en.json'
import { readString, writeString } from '../utils/storage'

export type Locale = 'zh' | 'en'
export type TranslationKey = keyof typeof zh

const messages: Record<Locale, Record<string, string>> = { zh, en }

function readLocale(): Locale {
  const locale = readString('alaric-locale', 'zh')
  return locale === 'en' ? 'en' : 'zh'
}

let currentLocale: Locale = readLocale()

export function setLocale(locale: Locale) {
  currentLocale = locale
  writeString('alaric-locale', locale)
  // Notify components to re-render
  window.dispatchEvent(new CustomEvent('alaric-locale-changed', { detail: locale }))
}

export function getLocale(): Locale {
  return currentLocale
}

export function t(key: TranslationKey, params?: Record<string, string | number> | string): string {
  const fallback = typeof params === 'string' ? params : undefined
  const replacements = typeof params === 'object' ? params : undefined
  let result = messages[currentLocale]?.[key] || messages.zh[key] || fallback || key
  if (replacements) {
    for (const [k, v] of Object.entries(replacements)) {
      result = result.replace(new RegExp(`\\{${k}\\}`, 'g'), String(v))
    }
  }
  return result
}

// React hook
import { useSyncExternalStore } from 'react'

function subscribe(cb: () => void) {
  window.addEventListener('alaric-locale-changed', cb)
  return () => window.removeEventListener('alaric-locale-changed', cb)
}

function getSnapshot() {
  return currentLocale
}

export function useTranslation() {
  const locale = useSyncExternalStore(subscribe, getSnapshot)
  return { t, locale, setLocale }
}
