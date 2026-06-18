# 前端视觉与排版调整方案

本文档用于规划 Alaric 前端下一轮视觉与排版调整。当前阶段只定方案，不改代码。

## 使用的技能

- `redesign-existing-projects`：用于既有项目审计，重点识别信息密度、视觉层级、通用组件痕迹和缺失状态。
- `frontend-design-direction`：用于确定适合 Alaric 的产品 UI 方向，避免把开发工具做成营销页。
- `make-interfaces-feel-better`：用于落到具体设计工程细节，包括间距、字号、边框、命中区域、动效和交互状态。

`design-taste-frontend` 更适合 landing page、作品集和营销站。Alaric 是私人自用的本地 AI coding assistant，主要是高频工作台界面，因此本轮只借鉴它的审计方法，不采用营销页式重构。

## 设计判断

Alaric 应该被当作“长时间使用的本地开发工作台”，不是公开发布产品，也不是展示型网站。

- **目的**：让个人开发者快速恢复上下文、发起任务、查看变更、复跑验证、处理失败恢复。
- **受众**：单人高频使用者，关心可扫描、低干扰、少误操作，而不是视觉炫技。
- **语气**：安静、技术化、克制、清晰。
- **密度目标**：默认中等密度，必要信息一屏可见，低频信息折叠或延后展示。
- **记忆点**：围绕“当前任务”组织界面，让页面第一眼不是功能集合，而是下一步行动。
- **约束**：沿用 React、Tailwind v4、CSS variables、lucide-react 和现有三栏架构；不引入新的 UI 框架。

## 当前问题诊断

### 1. 信息入口过多

桌面端同时出现顶部全局控制、左侧会话列表、中间 session tabs、当前任务条、右侧上下文 tab、底部状态栏和输入区。功能都可用，但第一眼会被多个入口同时拉扯。

重点表现：

- 顶部栏图标和状态较多，但没有明确主次。
- 左侧会话列表密度高，历史会话标题重复时扫描成本较高。
- 中间 `SessionTabs` 和左侧会话列表存在信息重复。
- 右侧上下文虽然已收敛，但顶部仍有较多小号文字和操作。
- 底部状态栏、上下文插入、智能模式、输入框同时占据注意力。

### 2. 视觉层级偏弱

现有界面大量依赖细边框、`text-xs`、低对比文字和相近背景色来分区。整体稳定，但缺少明显的主视线。

重点表现：

- 空状态的“Alaric + 模板卡片”没有成为足够强的主焦点。
- 四张主模板卡片权重接近，看起来像功能清单。
- 多数区域都使用类似的边框和圆角，层级差别不明显。
- 状态信息、说明文字和操作按钮的字体大小过于接近。

### 3. 空状态像功能面板，不像工作流入口

当前空状态展示 4 个主任务卡 + 多个次级按钮。它有用，但更像一个模板面板，而不是“下一步做什么”的引导。

应该调整为：

- 一个主行动区：继续推进 / 输入任务。
- 一组轻量快捷动作：修验证、看变更、本地门禁。
- 低频动作放到“更多模板”或次级行，不抢第一眼。

### 4. 移动端可用但不优雅

390px 宽度下没有横向溢出，这是优点。但移动端仍存在明显的视觉压力。

重点表现：

- 顶部横向 session tabs 在窄屏被截断，信息价值不高。
- 空状态卡片纵向堆叠后，每张卡占用较大高度。
- 底部输入区、状态栏和浮动按钮同时存在时，下方显得拥挤。
- 移动端应优先保留“当前任务 + 输入 + 快捷动作”，而不是保留桌面端的所有导航痕迹。

### 5. 组件细节还不够统一

现有 CSS 同时存在全局 `.card`、`.btn`、大量 inline style 和 Tailwind class。短期可维护，但视觉细节容易分散。

重点表现：

- 多处使用 `transition-all` 或宽泛 transition，交互动效不够精准。
- 小图标按钮视觉尺寸小，实际命中区域也偏小。
- 动态数字和状态计数未形成统一的 tabular number 策略。
- 卡片、输入区、面板和按钮的 radius 规则没有形成明确层级。

## 调整原则

1. **不重写架构**：保留三栏工作台、移动端抽屉、右侧上下文体系。
2. **先降噪，再美化**：先减少重复入口和过密文本，再调颜色、圆角、动效。
3. **默认看当前任务**：页面中心应优先回答“我现在在做什么、下一步是什么”。
4. **详情延后展示**：低频能力不删除，但不占默认视线。
5. **桌面和移动分开设计**：移动端不是缩小版桌面。
6. **不引入新依赖**：使用现有 Tailwind、CSS variables、lucide-react。
7. **自用优先**：不做发布页，不做品牌包装，不为了视觉牺牲效率。

## 目标状态

完成后，前端应达到以下效果：

- 桌面端第一眼明确：左边是上下文，中间是当前任务，右边是验证/变更/文件。
- 空状态更像任务启动器，而不是功能陈列架。
- 常用入口减少到一眼能理解，低频入口仍可通过更多菜单访问。
- 移动端以“任务 + 输入”为核心，隐藏或折叠桌面端重复导航。
- 字号、行高、边框、背景层级更统一，长时间使用不累。
- 所有改动可通过现有 Vitest、lint、build 和 smoke 验证。

## 阶段任务

### 阶段 1：全局视觉基线

目标：建立更稳定的视觉层级，不碰业务逻辑。

建议改动：

- 在 `frontend/src/styles/globals.css` 增加面板、工具栏、卡片、紧凑文字的语义化 CSS 变量。
- 明确 radius 层级：面板 8px，卡片 6px，内部按钮 4px，pill 仅用于状态或模型选择。
- 增加 `font-variant-numeric: tabular-nums` 给计数、时间、状态数字。
- 把常用过渡从 `transition-all` 收敛为 `background-color, border-color, color, transform, opacity`。
- 统一暗色背景层级，减少 `bg2/bg3` 在相邻区域的跳变。

主要文件：

- `frontend/src/styles/globals.css`
- `frontend/src/components/layout/Header.tsx`
- `frontend/src/components/layout/StatusBar.tsx`

验收标准：

- 桌面端整体仍是暗色工作台，但主区域比边栏更安静。
- 图标按钮 hover、active、focus 状态清晰。
- 无横向滚动，无文本重叠。

### 阶段 2：空状态任务启动器重排

目标：把空状态从“模板卡片墙”调整为“下一步行动面板”。

建议改动：

- `TaskLauncher` 改成一个主行动区 + 三个次级快捷动作。
- 默认主行动优先展示“继续推进”，其余如“修复验证失败 / 看变更 / 本地门禁”作为短按钮。
- “补测试 / 小范围重构 / 更新文档进度 / 个人周检”收进更轻的次级入口。
- 桌面端保持居中但降低卡片边框重量；移动端改为紧凑列表。
- “打开本地项目”按钮从绝对定位角落改为和空状态协同展示，避免像漂浮补丁。

主要文件：

- `frontend/src/components/chat/TaskLauncher.tsx`
- `frontend/src/components/chat/ChatView.tsx`
- `frontend/src/i18n/zh.json`
- `frontend/src/i18n/en.json`

验收标准：

- 空状态第一眼只突出一个主动作。
- 390px 宽度下不用读完整卡片墙也能发起任务。
- 任务模板能力不减少。

### 阶段 3：顶部栏与 session tabs 降噪

目标：减少顶部重复导航，让当前任务信息更清楚。

建议改动：

- 桌面端 `Header` 保留品牌、命令中心、工作台开关、模型、设置、主题；把低频布局按钮视觉弱化。
- `SessionTabs` 桌面端最多展示当前会话 + 少量最近会话，历史会话主要交给左侧。
- 移动端隐藏横向 session tabs，只保留 `CurrentTaskBar`。
- `CurrentTaskBar` 从“标题 + 消息数 + 变更/验证按钮”调整为更清晰的当前任务摘要。
- 当无会话或空消息时，避免重复显示一长串历史会话标题。

主要文件：

- `frontend/src/components/layout/Header.tsx`
- `frontend/src/components/chat/SessionTabs.tsx`
- `frontend/src/components/chat/ChatView.tsx`

验收标准：

- 桌面端顶部高度不增加，但视觉元素更少。
- 移动端顶部不再出现被截断的横向会话标题。
- 变更和验证入口仍可一键打开。

### 阶段 4：左侧会话列表扫描优化

目标：让左侧从“长文本列表”变成更可扫描的上下文栏。

建议改动：

- 会话组标题更轻，当前会话更明显。
- 会话行增加稳定高度和更好的 hover/focus/active 状态。
- 归档和删除按钮默认只在 hover/focus 时显示，但命中区域不小于 32px。
- 重复标题可显示较短时间或模型信息，避免一串“Acceptance Smoke”难以区分。
- 搜索框和新会话按钮保留，但减少边框和背景噪音。

主要文件：

- `frontend/src/components/layout/LeftTree.tsx`
- `frontend/src/styles/globals.css`

验收标准：

- 30 个历史会话时仍能快速定位当前会话。
- 当前会话、hover 会话、普通会话三种状态区别明确。
- 键盘 focus 可见。

### 阶段 5：右侧上下文面板摘要化

目标：右侧默认展示摘要，详情按需展开。

建议改动：

- 保留主 tab：文件、变更、验证。
- `changes` 默认只显示当前 Git 状态摘要、关键风险和入口按钮，不在顶部堆长说明。
- `diagnostics` 默认显示最近验证状态和推荐命令，详细 health 数据下沉。
- `workspace/editor` 空状态更紧凑，减少大面积居中按钮。
- 更多菜单继续承载 events、memory、mcp、cost、extensions 等低频功能。

主要文件：

- `frontend/src/components/layout/RightContext.tsx`
- `frontend/src/components/inspector/ChangesTab.tsx`
- `frontend/src/components/inspector/HealthTab.tsx`
- `frontend/src/components/inspector/WorkspaceTab.tsx`

验收标准：

- 右侧默认不是说明文字面板，而是行动摘要。
- 低频功能没有被删除。
- `smoke:daily-workflow` 仍能覆盖主要入口。

### 阶段 6：输入区与状态栏减负

目标：让底部区域更像输入工具，而不是第三个信息面板。

建议改动：

- `ContextHints`、`ContextQuickInsert`、`PermissionModeIndicator` 默认更紧凑。
- 移动端只保留一行关键状态，其他上下文入口进入展开菜单。
- 状态栏保留 Idle、快捷键帮助等关键状态，低频状态收敛。
- 输入框聚焦时突出输入边界，非聚焦时弱化背景。

主要文件：

- `frontend/src/components/chat/InputArea.tsx`
- `frontend/src/components/chat/composer/ComposerInputBar.tsx`
- `frontend/src/components/chat/ContextHints.tsx`
- `frontend/src/components/chat/ContextQuickInsert.tsx`
- `frontend/src/components/chat/PermissionModeIndicator.tsx`
- `frontend/src/components/layout/StatusBar.tsx`

验收标准：

- 底部高度在桌面和移动端都更稳定。
- 输入区聚焦态清楚，不遮挡主要内容。
- 常用上下文插入仍可达。

## 不做的事

- 不改后端 API。
- 不改任务执行逻辑。
- 不引入 shadcn、Radix Themes、Fluent UI 等新 UI 框架。
- 不做公开官网、landing page 或发布页。
- 不删除低频功能，只调整默认层级。
- 不提交任何 API Key、token、cookie、Bearer value、密码或 private value。

## 推荐推进顺序

1. 阶段 2：空状态任务启动器重排。
2. 阶段 3：顶部栏与 session tabs 降噪。
3. 阶段 6：输入区与状态栏减负。
4. 阶段 4：左侧会话列表扫描优化。
5. 阶段 5：右侧上下文面板摘要化。
6. 阶段 1：全局视觉基线可穿插进行，但每次只服务当前组件，避免一次性大改 CSS。

这个顺序优先解决你主观感受到的“信息太密集”，同时降低一次性重构风险。

## 每阶段验证

每个阶段完成后至少运行：

```powershell
cd frontend
npm run lint
npm run build:embed
```

涉及组件逻辑时补充 targeted test：

```powershell
cd frontend
npm test -- 相关测试文件
```

涉及主工作流时补充 smoke：

```powershell
cd frontend
npm run smoke:daily-workflow
npm run smoke:run-details
```

提交前运行：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly
```

阶段性完成后运行：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick
```

## 验收清单

- 桌面端 1440x900：第一眼能分清当前任务、输入区、左右辅助面板。
- 移动端 390x844：没有横向滚动，没有被截断的主要导航文字。
- 空状态：主动作明确，次级动作不抢焦点。
- 顶部栏：低频图标不与主要任务争夺注意力。
- 左侧栏：当前会话明显，历史会话可扫描。
- 右侧栏：默认是摘要和行动，不是长说明文字。
- 输入区：聚焦态明确，底部信息不过载。
- 键盘 focus：主要按钮、会话项、模板项可见。
- 文案：除专业术语外使用中文，避免营销化表达。
- 安全：不新增或提交任何敏感值。

## 后续记录方式

后续每完成一个阶段，在 `DEV_PROGRESS.md` 追加记录：

- 完成的阶段。
- 改动的主要文件。
- 视觉效果变化。
- 验证命令和结果。
- 是否有未完成的视觉债务。
