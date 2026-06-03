import zh from './zh.json'
import { readString, writeString } from '../utils/storage'

export type Locale = 'zh' | 'en'
export type TranslationKey = keyof typeof zh

const messages: Partial<Record<Locale, Record<string, string>>> = { zh }
const localeLoaders: Record<Locale, () => Promise<Record<string, string>>> = {
  zh: () => Promise.resolve(zh),
  en: () => import('./en.json').then((module) => module.default),
}
const localeLoadPromises: Partial<Record<Locale, Promise<Record<string, string>>>> = {}

function readLocale(): Locale {
  const locale = readString('alaric-locale', 'zh')
  return locale === 'en' ? 'en' : 'zh'
}

let currentLocale: Locale = readLocale()

export function preloadLocale(locale: Locale): Promise<Record<string, string>> {
  if (messages[locale]) return Promise.resolve(messages[locale])
  localeLoadPromises[locale] ||= localeLoaders[locale]().then((loaded) => {
    messages[locale] = loaded
    return loaded
  })
  return localeLoadPromises[locale]
}

if (currentLocale !== 'zh') {
  void preloadLocale(currentLocale).then(() => {
    notifyLocaleChanged(currentLocale)
  })
}

export async function setLocale(locale: Locale) {
  await preloadLocale(locale)
  currentLocale = locale
  writeString('alaric-locale', locale)
  notifyLocaleChanged(locale)
}

export function getLocale(): Locale {
  return currentLocale
}

export function t(key: TranslationKey, params?: Record<string, string | number> | string): string {
  const fallback = typeof params === 'string' ? params : undefined
  const replacements = typeof params === 'object' ? params : undefined
  let result = messages[currentLocale]?.[key] || messages.zh?.[key] || fallback || key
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
  if (typeof window === 'undefined') return () => {}
  window.addEventListener('alaric-locale-changed', cb)
  return () => window.removeEventListener('alaric-locale-changed', cb)
}

function getSnapshot() {
  return currentLocale
}

export function useTranslation() {
  const locale = useSyncExternalStore(subscribe, getSnapshot)
  return { t, locale, setLocale: (nextLocale: Locale) => { void setLocale(nextLocale) } }
}

function notifyLocaleChanged(locale: Locale) {
  if (typeof window === 'undefined') return
  window.dispatchEvent(new CustomEvent('alaric-locale-changed', { detail: locale }))
}
