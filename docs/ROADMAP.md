# Alaric 开发路线图

## 当前批次: Batch 1 — 代码重构 (2026-05-15)

### 1.1 抽取 `useMonaco` Hook

**现状**: MonacoEditor.tsx 内联了 Monaco 加载、语言检测、LSP 诊断同步、主题同步等逻辑。  
**目标**: 抽取为 `hooks/useMonaco.ts`，MonacoEditor 只负责渲染。

**前端改动**:
- 新建 `hooks/useMonaco.ts`
- MonacoEditor.tsx 简化为使用 hook

**后端改动**: 无

**自审要点**:
- [ ] TypeScript 编译通过
- [ ] Monaco 加载、语言切换、诊断标记、主题同步均正常
- [ ] 旧 MonacoEditor 接口不变，不破坏 InputArea/RightPanel 调用

---

### 1.2 抽取 `FileTree` 组件

**现状**: WorkspaceTab.tsx 内联了文件树递归渲染逻辑。  
**目标**: 抽取为 `components/common/FileTree.tsx`，WorkspaceTab 和 @ 文件引用复用。

**前端改动**:
- 新建 `components/common/FileTree.tsx`
- WorkspaceTab.tsx 使用 `<FileTree>`
- InputArea.tsx 的 @ 文件引用可使用同一组件获取文件列表

**后端改动**: 无（仍使用 `/api/workspace/tree`）

**自审要点**:
- [ ] TypeScript 编译通过
- [ ] WorkspaceTab 文件树功能不变
- [ ] @ 文件引用功能不变
- [ ] 展开折叠、搜索过滤正常

---

### 1.3 抽取 `sse.ts` 服务

**现状**: InputArea.tsx 内联了 `createSSEStream` 和 `pollEvents` 函数。  
**目标**: 移到 `services/sse.ts`，与 `api.ts` 同级。

**前端改动**:
- 新建 `services/sse.ts`
- InputArea.tsx import 改为从 `services/sse`

**后端改动**: 无（SSE 端点不变）

**自审要点**:
- [ ] TypeScript 编译通过
- [ ] SSE 流式响应正常
- [ ] 轮询回退正常
- [ ] 自动重连正常

---

### 1.4 会话分组（按日期）

**现状**: 会话列表扁平排列，数量多时难以定位。  
**目标**: 按日期分组（今天/昨天/本周/更早），可折叠。

**前端改动**:
- Sidebar.tsx 会话列表增加日期分组逻辑
- 每组可折叠展开

**后端改动**: 无（仍使用 `/api/sessions`）

**自审要点**:
- [ ] TypeScript 编译通过
- [ ] 无会话时不显示分组
- [ ] 归档会话不参与分组
- [ ] 搜索仍正常工作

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
