import { useEffect } from 'react'
import { X, Monitor, Zap, Settings, Shield, Eye, Sparkles, Bell, Wrench, GitBranch } from 'lucide-react'
import { useSettingsStore, type ApprovalMode } from '../../store/settingsStore'
import { logoutAuthSession } from '../../services/auth'

interface SettingsPanelProps {
  onClose: () => void
}

interface ToggleDef {
  key: keyof ReturnType<typeof useSettingsStore.getState>
  label: string
  desc: string
  icon: typeof Sparkles
  category: 'features' | 'upcoming'
}

const toggles: ToggleDef[] = [
  { key: 'storylineEnabled', label: '代码故事线', desc: 'Inspector → 展示 AI 生成的项目演进故事', icon: Sparkles, category: 'features' },
  { key: 'achievementsEnabled', label: '小火人成就', desc: '完成里程碑时弹出成就通知', icon: Bell, category: 'features' },
  { key: 'mcpEnabled', label: 'MCP 插件市场', desc: 'Inspector → 管理 MCP 服务器连接和工具', icon: Wrench, category: 'features' },
  { key: 'healthReportEnabled', label: '代码健康报告', desc: 'Inspector → 展示代码评分、LSP 诊断、Git 状态', icon: Monitor, category: 'features' },
  { key: 'digestEnabled', label: 'AI 工作报告', desc: '会话结束后自动生成人话版工作总结', icon: Settings, category: 'features' },
  { key: 'contextHintsEnabled', label: '智能嗅探建议', desc: '根据打开的文件自动推荐下一步操作', icon: Eye, category: 'features' },
  { key: 'verboseTools', label: '详细工具输出', desc: '关闭后工具调用默认折叠为一行摘要', icon: Eye, category: 'features' },
  { key: 'diffEditorEnabled', label: 'Diff 对比编辑器', desc: 'Changes Tab 点击文件查看 git diff 内容', icon: GitBranch, category: 'features' },
  { key: 'onboardingEnabled', label: '首次引导流程', desc: '新用户首次打开时显示 3 步上手指南', icon: Sparkles, category: 'features' },
  { key: 'contextMenuEnabled', label: '消息右键菜单', desc: '右键消息弹出操作菜单（复制/引用/收藏）', icon: Monitor, category: 'features' },
  { key: 'dataExportEnabled', label: '数据导出导入', desc: '设置 → 一键备份/恢复所有 Alaric 数据', icon: Settings, category: 'features' },
  { key: 'reviewEnabled', label: '一键验收审查', desc: 'AI 改完代码后展示改动说明+风险提示（审批模式）', icon: Shield, category: 'upcoming' },
  { key: 'warRoomEnabled', label: '项目作战室', desc: '打开即见项目状态、当前任务、下一步建议', icon: Monitor, category: 'upcoming' },
  { key: 'workshopEnabled', label: '需求工坊', desc: '结构化需求表单，无需反复描述需求', icon: Settings, category: 'upcoming' },
  { key: 'memoryEnabled', label: '项目记忆', desc: '自动学习你的偏好，永久记住项目规范', icon: Sparkles, category: 'upcoming' },
  { key: 'releaseNotesEnabled', label: '发布说明生成', desc: '一键生成面向用户的 Release Notes', icon: Sparkles, category: 'upcoming' },
]

const approvalModes: { mode: ApprovalMode; label: string; desc: string }[] = [
  { mode: 'manual', label: '手动审批', desc: '每次 AI 改动都需要你确认后才执行' },
  { mode: 'review-only', label: '仅审查', desc: 'AI 自动执行改动，完成后通知你审查' },
  { mode: 'auto', label: '全权代劳', desc: 'AI 自动执行所有改动，无需确认（高风险）' },
]

export default function SettingsPanel({ onClose }: SettingsPanelProps) {
  const store = useSettingsStore()

  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose()
    }
    document.addEventListener('keydown', handler)
    return () => document.removeEventListener('keydown', handler)
  }, [onClose])

  return (
    <div className="fixed inset-0 z-[200] flex items-center justify-center settings-panel" style={{ background: 'rgba(0,0,0,0.5)' }} onClick={onClose}>
      <div className="w-[520px] max-h-[85vh] rounded-xl overflow-hidden shadow-2xl flex flex-col" style={{ background: 'var(--bg2)', border: '1px solid var(--border)' }} onClick={(e) => e.stopPropagation()}>
        <div className="flex items-center justify-between px-4 py-3 border-b shrink-0" style={{ borderColor: 'var(--border)' }}>
          <div className="flex items-center gap-2">
            <Settings size={16} style={{ color: 'var(--accent)' }} />
            <span className="text-sm font-bold" style={{ color: 'var(--text)' }}>设置</span>
          </div>
          <button onClick={onClose} className="p-1 rounded transition-colors hover:opacity-80" style={{ color: 'var(--text2)' }}><X size={16} /></button>
        </div>

        <div className="overflow-y-auto flex-1">
          <Section icon={Monitor} title="外观">
            <div className="flex items-center gap-2 mb-2">
              {(['dark', 'light'] as const).map((t) => (
                <button key={t}
                  onClick={() => store.theme !== t && store.toggleTheme()}
                  className="flex-1 px-3 py-2 rounded text-xs transition-colors"
                  style={{
                    background: store.theme === t ? 'var(--accent)' : 'var(--bg3)',
                    color: store.theme === t ? '#fff' : 'var(--text2)',
                  }}>
                  {t === 'dark' ? '深色' : '浅色'}
                </button>
              ))}
            </div>
            <label className="flex items-center gap-2.5 cursor-pointer">
              <Bell size={13} style={{ color: store.desktopNotify ? 'var(--accent)' : 'var(--text2)' }} />
              <span className="text-xs flex-1" style={{ color: store.desktopNotify ? 'var(--text)' : 'var(--text2)' }}>桌面通知（任务完成时提醒）</span>
              <ToggleSwitch checked={store.desktopNotify} onChange={() => store.toggleDesktopNotify()} />
            </label>
            <label className="flex items-center gap-2.5 cursor-pointer mt-2">
              <Monitor size={13} style={{ color: store.themeAuto ? 'var(--accent)' : 'var(--text2)' }} />
              <span className="text-xs flex-1" style={{ color: store.themeAuto ? 'var(--text)' : 'var(--text2)' }}>跟随系统自动切换主题</span>
              <ToggleSwitch checked={store.themeAuto} onChange={() => store.setThemeAuto(!store.themeAuto)} />
            </label>
          </Section>

          <Section icon={Shield} title="AI 改动审批模式">
            <div className="space-y-1.5">
              {approvalModes.map(({ mode, label, desc }) => (
                <label key={mode}
                  className="flex items-start gap-2.5 px-3 py-2 rounded cursor-pointer transition-colors"
                  style={{ background: store.approvalMode === mode ? 'var(--bg3)' : 'transparent' }}>
                  <input
                    type="radio"
                    name="approval"
                    checked={store.approvalMode === mode}
                    onChange={() => store.setApprovalMode(mode)}
                    className="mt-0.5"
                  />
                  <div className="flex-1 min-w-0">
                    <div className="text-xs font-medium" style={{ color: 'var(--text)' }}>{label}</div>
                    <div className="text-xs mt-0.5" style={{ color: 'var(--text2)' }}>{desc}</div>
                  </div>
                </label>
              ))}
            </div>
            <ToggleRow
              icon={Zap}
              label="自动运行重型验证"
              desc="默认只自动跑轻量检查；开启后才会自动执行 go test、前端 lint 和 build。"
              checked={store.autoRunHeavyValidation}
              onChange={() => store.toggleSetting('autoRunHeavyValidation')}
            />
          </Section>

          <Section icon={Zap} title="已上线功能">
            <div className="space-y-0.5">
              {toggles.filter((t) => t.category === 'features').map(({ key, label, desc, icon: Icon }) => (
                <ToggleRow key={key} icon={Icon} label={label} desc={desc} checked={store[key] as boolean} onChange={() => store.toggleSetting(key)} />
              ))}
            </div>
          </Section>

          <Section icon={Sparkles} title="即将上线（可提前开启预览）">
            <div className="space-y-0.5">
              {toggles.filter((t) => t.category === 'upcoming').map(({ key, label, desc, icon: Icon }) => (
                <ToggleRow key={key} icon={Icon} label={label} desc={desc} checked={store[key] as boolean} onChange={() => store.toggleSetting(key)} />
              ))}
            </div>
          </Section>

          <Section icon={Zap} title="快捷键">
            <div className="space-y-1 text-xs">
              {[
                ['Ctrl+K', '命令面板'], ['Ctrl+N', '新会话'], ['Ctrl+J', '终端'],
                ['Ctrl+I', '检查器'], ['Ctrl+Enter', '发送'], ['Ctrl+Z', 'Zen模式'],
                ['Ctrl+,', '设置'], ['Ctrl+Shift+C', '复制AI回复'], ['?', '键盘帮助'],
              ].map(([key, desc]) => (
                <div key={key} className="flex justify-between py-0.5">
                  <span style={{ color: 'var(--text2)' }}>{desc}</span>
                  <kbd className="px-2 py-0.5 rounded text-xs" style={{ background: 'var(--bg3)', color: 'var(--accent)', fontFamily: 'var(--font-mono)' }}>{key}</kbd>
                </div>
              ))}
            </div>
          </Section>
        </div>

        <div className="px-4 py-3 border-t shrink-0 flex items-center justify-between" style={{ borderColor: 'var(--border)' }}>
          <button
            onClick={() => {
              logoutAuthSession().finally(() => {
                document.dispatchEvent(new CustomEvent('alaric-auth-logout'))
                onClose()
              })
            }}
            className="px-3 py-1.5 rounded text-xs transition-colors"
            style={{ background: 'var(--bg3)', color: 'var(--text2)' }}
          >
            退出登录
          </button>
          <div className="flex items-center gap-3">
            <span className="text-xs" style={{ color: 'var(--text2)' }}>设置自动保存</span>
            <button onClick={onClose}
              className="px-4 py-1.5 rounded text-xs font-medium transition-colors"
              style={{ background: 'var(--accent)', color: '#fff' }}>
              完成
            </button>
          </div>
        </div>
      </div>
    </div>
  )
}

function Section({ icon: Icon, title, children }: { icon: typeof Settings; title: string; children: React.ReactNode }) {
  return (
    <div className="px-4 py-3" style={{ borderBottom: '1px solid var(--border)' }}>
      <div className="flex items-center gap-2 mb-2 text-xs font-medium" style={{ color: 'var(--text)' }}>
        <Icon size={13} />
        {title}
      </div>
      {children}
    </div>
  )
}

function ToggleRow({ icon: Icon, label, desc, checked, onChange }: {
  icon: typeof Sparkles; label: string; desc: string; checked: boolean; onChange: () => void
}) {
  return (
    <div
      role="switch"
      aria-checked={checked}
      tabIndex={0}
      onClick={onChange}
      onKeyDown={(e) => {
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault()
          onChange()
        }
      }}
      className="flex items-center gap-2.5 px-2 py-1.5 rounded cursor-pointer transition-colors hover:opacity-90"
      style={{ background: checked ? 'var(--bg3)' : 'transparent' }}>
      <Icon size={13} style={{ color: checked ? 'var(--accent)' : 'var(--text2)', flexShrink: 0 }} />
      <div className="flex-1 min-w-0">
        <div className="text-xs font-medium" style={{ color: checked ? 'var(--text)' : 'var(--text2)' }}>{label}</div>
        <div className="text-xs mt-0.5" style={{ color: 'var(--text2)', fontSize: '10px' }}>{desc}</div>
      </div>
      <ToggleSwitch checked={checked} />
    </div>
  )
}

function ToggleSwitch({ checked, onChange }: { checked: boolean; onChange?: () => void }) {
  return (
    <div
      onClick={(e) => {
        if (!onChange) return
        e.preventDefault()
        onChange()
      }}
      className="relative w-9 h-5 rounded-full cursor-pointer transition-colors shrink-0"
      style={{ background: checked ? 'var(--accent)' : 'var(--border)' }}>
      <div className="absolute top-0.5 w-4 h-4 rounded-full bg-white transition-all shadow"
        style={{ left: checked ? 'calc(100% - 18px)' : '2px' }} />
    </div>
  )
}
