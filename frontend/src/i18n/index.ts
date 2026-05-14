import zh from './zh.json'
import en from './en.json'

export type Locale = 'zh' | 'en'
export type TranslationKey = keyof typeof zh

const messages: Record<Locale, Record<string, string>> = { zh, en }

let currentLocale: Locale = (localStorage.getItem('alaric-locale') as Locale) || 'zh'

export function setLocale(locale: Locale) {
  currentLocale = locale
  localStorage.setItem('alaric-locale', locale)
  // Notify components to re-render
  window.dispatchEvent(new CustomEvent('alaric-locale-changed', { detail: locale }))
}

export function getLocale(): Locale {
  return currentLocale
}

export function t(key: TranslationKey, fallback?: string): string {
  return messages[currentLocale]?.[key] || messages.zh[key] || fallback || key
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
