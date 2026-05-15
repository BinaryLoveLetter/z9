import { create } from 'zustand'

export interface Achievement {
  id: string
  title: string
  desc: string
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
    title: '初火',
    desc: '完成第一次 AI 对话',
    icon: '🔥',
    condition: (s) => s.totalConversations >= 1,
  },
  {
    id: 'bug-hunter',
    title: '灭 Bug 大师',
    desc: '累计修复 10 个 Bug',
    icon: '🐛',
    condition: (s) => s.bugsFixed >= 10,
  },
  {
    id: 'documenter',
    title: '文档之光',
    desc: '累计撰写 500 行注释/文档',
    icon: '📝',
    condition: (s) => s.docsLines >= 500,
  },
  {
    id: 'streak-7',
    title: '连续冲刺',
    desc: '连续 7 天使用 Alaric',
    icon: '⚡',
    condition: (s) => s.consecutiveDays >= 7,
  },
  {
    id: 'architect',
    title: '架构师',
    desc: '创建了 5 个 package',
    icon: '🏗️',
    condition: (s) => s.packages >= 5,
  },
  {
    id: 'night-owl',
    title: '夜猫子',
    desc: '在深夜使用 Alaric',
    icon: '🦉',
    condition: (s) => s.nightSessions >= 1,
  },
  {
    id: 'chatter',
    title: '话痨模式',
    desc: '单次会话超过 100 条消息',
    icon: '💬',
    condition: (s) => s.maxSessionMessages >= 100,
  },
  {
    id: 'multitool',
    title: '多面手',
    desc: '使用了 5 种以上的工具',
    icon: '🔧',
    condition: (s) => s.toolsUsed.length >= 5,
  },
  {
    id: 'centurion',
    title: '百战老将',
    desc: '累计完成 100 次对话',
    icon: '💯',
    condition: (s) => s.totalConversations >= 100,
  },
  {
    id: 'tester',
    title: '测试狂人',
    desc: '累计编写 50 个测试用例',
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
  try {
    const raw = localStorage.getItem('alaric-achievements')
    if (raw) return { ...defaultStats(), ...JSON.parse(raw) }
  } catch { /* ignore */ }
  return defaultStats()
}

function saveStats(stats: AchievementStats) {
  localStorage.setItem('alaric-achievements', JSON.stringify(stats))
}

function loadUnlocked(): string[] {
  try {
    const raw = localStorage.getItem('alaric-achievements-unlocked')
    if (raw) return JSON.parse(raw)
  } catch { /* ignore */ }
  return []
}

function saveUnlocked(ids: string[]) {
  localStorage.setItem('alaric-achievements-unlocked', JSON.stringify(ids))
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
