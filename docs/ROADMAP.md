# Alaric 开发路线图

## 当前批次: Batch 1 — 代码重构 (2026-05-15)

### 1.1 抽取 `useMonaco` Hook ✅

**状态**: 已完成。`hooks/useMonaco.ts` 已存在，MonacoEditor.tsx 已使用该 hook。

---

### 1.2 抽取 `FileTree` 组件 ✅

**状态**: 已完成。`components/common/FileTree.tsx` 已存在。

---

### 1.3 抽取 `sse.ts` 服务 ✅

**状态**: 已完成。`services/sse.ts` 已存在。

---

### 1.4 会话分组（按日期） ✅

**状态**: 已完成。`LeftTree.tsx` 会话列表按今天/昨天/本周/更早分组，每组可折叠。i18n 已支持中英文。

---

## 后续批次

### Batch 2: 功能深度
- 2.1 Model Effort 控制
- 2.2 拖拽调整面板宽度
- 2.3 快捷键自定义

### Batch 3: 生态扩展
- 3.1 MCP 插件一键安装
- 3.2 Skills 技能包
- 3.3 远程 Web 部署

### Backlog: 体验完善
- 消息撤回 Undo Send
- 行号引用增强 @file#L10-20
- 代码块行号显示
- PWA 离线支持
- i18n 全覆盖
