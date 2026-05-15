# 遗留任务执行计划

## 已完成 (本轮)

### Phase 1-4
- [x] Verbose/Summary 工具输出切换
- [x] StatusBar 实时 token 用量
- [x] 会话归档 + 删除
- [x] SSE 自动重连
- [x] 会话快速切换标签
- [x] 跟随系统自动主题
- [x] 自定义斜杠命令
- [x] MCP 安装引导
- [x] 消息撤回
- [x] 快捷键展示
- [x] PWA manifest

### 代码重构 (Batch 1)
- [x] hooks/useMonaco.ts
- [x] common/FileTree.tsx
- [x] services/sse.ts

### 对标优化
- [x] Transcript 对话记录
- [x] 消息气泡 Claude Code 风格
- [x] ToolCard 美化
- [x] 侧边栏 16 tab (已改为 Finder 树形)
- [x] @ 文件引用 + ! 终端 + / 斜杠
- [x] Zen 模式 + 桌面通知
- [x] 代码片段库 + 成本仪表板
- [x] Diff 对比 + 右键菜单
- [x] 原生文件夹选择器
- [x] API 错误人性化
- [x] AppDialog 自定义弹窗
- [x] 拖拽面板分隔线
- [x] 5 层上下文管理
- [x] Circuit Breaker

### 全链路修复
- [x] Memory: 每 5 轮注入 + System 角色 + 去重
- [x] Chronicle → 上下文注入
- [x] Goal → harness 注入
- [x] Agent → harness 注入 (defaultAgentContextProvider)
- [x] 工具错误结果保留原始输出
- [x] go vet sync.RWMutex 警告

### 前端重构
- [x] Finder 风格三栏布局
- [x] LeftTree 树形导航 (5 组可折叠)
- [x] RightContext 多 Tab 面板
- [x] 项目文件夹 → 聊天区左下角
- [x] Windows DirFS 路径修复
- [x] CORS 头 ES module 修复

---

## 真正遗留

| # | 任务 | 说明 |
|---|------|------|
| 1 | Model Effort 后端传参 | 需将 effort 传给模型 API |
| 2 | i18n 逐组件替换 | 翻译文件已就绪 (90+ key) |
| 3 | 快捷键自定义面板 | 键位映射表 + 冲突检测 |
