import { create } from 'zustand'
import { readJSON, readJSONArray, writeJSON } from '../utils/storage'
import type { TranslationKey } from '../i18n'

export interface Achievement {
  id: string
  titleKey: TranslationKey  // i18n translation key for title
  descKey: TranslationKey   // i18n translation key for description
  icon: string // emoji
  unlockedAt?: number
  condition: (stats: AchievementStats) => boolean
}

export interface AchievementStats {
  totalConversations: number
  totalMessages: number
  maxSessionMessages: number // max messages in a single session
  bugsFixed: number
  featuresBuilt: number
  docsLines: number
  testCases: number
  consecutiveDays: number
  lastActiveDate: string
  nightSessions: number
  packages: number
  toolsUsed: string[]
}

// All achievements
export const ACHIEVEMENTS: Achievement[] = [
  {
    id: 'first-flame',
    titleKey: 'achievement.firstFlame' as const,
    descKey: 'achievement.firstFlameDesc' as const,
    icon: '🔥',
    condition: (s) => s.totalConversations >= 1,
  },
  {
    id: 'bug-hunter',
    titleKey: 'achievement.bugHunter' as const,
    descKey: 'achievement.bugHunterDesc' as const,
    icon: '🐛',
    condition: (s) => s.bugsFixed >= 10,
  },
  {
    id: 'documenter',
    titleKey: 'achievement.documenter' as const,
    descKey: 'achievement.documenterDesc' as const,
    icon: '📝',
    condition: (s) => s.docsLines >= 500,
  },
  {
    id: 'streak-7',
    titleKey: 'achievement.streak7' as const,
    descKey: 'achievement.streak7Desc' as const,
    icon: '⚡',
    condition: (s) => s.consecutiveDays >= 7,
  },
  {
    id: 'architect',
    titleKey: 'achievement.architect' as const,
    descKey: 'achievement.architectDesc' as const,
    icon: '🏗️',
    condition: (s) => s.packages >= 5,
  },
  {
    id: 'night-owl',
    titleKey: 'achievement.nightOwl' as const,
    descKey: 'achievement.nightOwlDesc' as const,
    icon: '🦉',
    condition: (s) => s.nightSessions >= 1,
  },
  {
    id: 'chatter',
    titleKey: 'achievement.chatter' as const,
    descKey: 'achievement.chatterDesc' as const,
    icon: '💬',
    condition: (s) => s.maxSessionMessages >= 100,
  },
  {
    id: 'multitool',
    titleKey: 'achievement.multitool' as const,
    descKey: 'achievement.multitoolDesc' as const,
    icon: '🔧',
    condition: (s) => s.toolsUsed.length >= 5,
  },
  {
    id: 'centurion',
    titleKey: 'achievement.centurion' as const,
    descKey: 'achievement.centurionDesc' as const,
    icon: '💯',
    condition: (s) => s.totalConversations >= 100,
  },
  {
    id: 'tester',
    titleKey: 'achievement.tester' as const,
    descKey: 'achievement.testerDesc' as const,
    icon: '🧪',
    condition: (s) => s.testCases >= 50,
  },
]

function defaultStats(): AchievementStats {
  return {
    totalConversations: 0,
    totalMessages: 0,
    maxSessionMessages: 0,
    bugsFixed: 0,
    featuresBuilt: 0,
    docsLines: 0,
    testCases: 0,
    consecutiveDays: 0,
    lastActiveDate: '',
    nightSessions: 0,
    packages: 0,
    toolsUsed: [],
  }
}

function loadStats(): AchievementStats {
  return { ...defaultStats(), ...readJSON<Partial<AchievementStats>>('alaric-achievements', {}) }
}

function saveStats(stats: AchievementStats) {
  writeJSON('alaric-achievements', stats)
}

function loadUnlocked(): string[] {
  return readJSONArray<string>('alaric-achievements-unlocked')
}

function saveUnlocked(ids: string[]) {
  writeJSON('alaric-achievements-unlocked', ids)
}

interface AchievementState {
  stats: AchievementStats
  unlocked: string[]
  newUnlock: string | null
  _showTimer: ReturnType<typeof setTimeout> | null // internal: cancel stale chains
  updateStats: (patch: Partial<AchievementStats>) => void
  checkAchievements: () => void
  dismissNewUnlock: () => void
}

export const useAchievementStore = create<AchievementState>((set, get) => ({
  stats: loadStats(),
  unlocked: loadUnlocked(),
  newUnlock: null,
  _showTimer: null,

  updateStats: (patch) => {
    const stats = { ...get().stats, ...patch }
    saveStats(stats)
    set({ stats })
    get().checkAchievements()
  },

  checkAchievements: () => {
    const { stats, unlocked, _showTimer } = get()
    // Cancel any existing timer chain
    if (_showTimer) { clearTimeout(_showTimer); set({ _showTimer: null }) }

    const newUnlocked: string[] = []
    for (const ach of ACHIEVEMENTS) {
      if (!unlocked.includes(ach.id) && ach.condition(stats)) {
        newUnlocked.push(ach.id)
      }
    }
    if (newUnlocked.length > 0) {
      const allUnlocked = [...unlocked, ...newUnlocked]
      saveUnlocked(allUnlocked)
      set({ unlocked: allUnlocked, newUnlock: newUnlocked[0] })
      // Queue remaining unlocks
      if (newUnlocked.length > 1) {
        let idx = 1
        let timer: ReturnType<typeof setTimeout>
        const showNext = () => {
          if (idx < newUnlocked.length) {
            set({ newUnlock: newUnlocked[idx] })
            idx++
            timer = setTimeout(showNext, 3000)
            set({ _showTimer: timer })
          } else {
            set({ _showTimer: null })
          }
        }
        timer = setTimeout(showNext, 3000)
        set({ _showTimer: timer })
      }
    }
  },

  dismissNewUnlock: () => set({ newUnlock: null }),
}))

// ===== Tracker helpers (call these from components) =====

export function trackConversationComplete() {
  const store = useAchievementStore.getState()
  const today = new Date().toISOString().slice(0, 10)
  const prev = store.stats.lastActiveDate
  const yesterday = new Date(Date.now() - 86400000).toISOString().slice(0, 10)

  let consecutive = store.stats.consecutiveDays
  if (today !== prev) {
    if (prev === yesterday) {
      consecutive += 1 // consecutive day
    } else {
      consecutive = 1 // streak broken or first day
    }
  }

  store.updateStats({
    totalConversations: store.stats.totalConversations + 1,
    consecutiveDays: consecutive,
    lastActiveDate: today,
  })
}

export function trackBugFixed() {
  useAchievementStore.getState().updateStats({
    bugsFixed: useAchievementStore.getState().stats.bugsFixed + 1,
  })
}

export function trackFeatureBuilt() {
  useAchievementStore.getState().updateStats({
    featuresBuilt: useAchievementStore.getState().stats.featuresBuilt + 1,
  })
}

let sessionMessageCount = 0 // reset each session

export function trackMessages(count: number) {
  const store = useAchievementStore.getState()
  sessionMessageCount += count
  const total = store.stats.totalMessages + count
  const maxSession = Math.max(store.stats.maxSessionMessages, sessionMessageCount)
  // Night owl: track per session (once per session completion)
  const hour = new Date().getHours()
  let night = store.stats.nightSessions
  if (hour >= 23 || hour < 5) night += 1

  store.updateStats({ totalMessages: total, maxSessionMessages: maxSession, nightSessions: night })
}

export function trackToolUsed(toolName: string) {
  const store = useAchievementStore.getState()
  if (!store.stats.toolsUsed.includes(toolName)) {
    store.updateStats({ toolsUsed: [...store.stats.toolsUsed, toolName] })
  }
}

export function trackDocsWritten(lines: number) {
  useAchievementStore.getState().updateStats({
    docsLines: useAchievementStore.getState().stats.docsLines + lines,
  })
}

export function trackTestWritten(count: number) {
  useAchievementStore.getState().updateStats({
    testCases: useAchievementStore.getState().stats.testCases + count,
  })
}

export function trackPackageCreated() {
  useAchievementStore.getState().updateStats({
    packages: useAchievementStore.getState().stats.packages + 1,
  })
}
