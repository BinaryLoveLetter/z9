# 桌面能力发布前验收留档

## 目标

本记录用于发布前确认桌面能力已经形成可用闭环：能观察桌面，低风险输入动作必须经过审批，敏感窗口会被策略拒绝，失败时不会无限盲操作。本文档只保存文字证据，不保存真实桌面截图原图。

## 验收范围

| 范围 | 结论 | 证据 |
|---|---|---|
| 桌面能力声明 | 通过 | Windows capabilities 返回窗口枚举、当前窗口、截图、截图分析和低风险输入动作；输入动作标记为需要审批 |
| 真实只读观察 | 通过 | `TestDesktopSmokeReadOnlyWindows` 在当前 Windows 桌面通过，覆盖窗口枚举、当前窗口元数据、活动窗口截图和 PNG 解码 |
| 未审批输入拦截 | 通过 | 工具权限测试确认 `click`、`type_text`、`hotkey` 等输入动作默认返回 `ask`；无 Runtime 审批时 `ExecuteTool` 会拒绝执行 |
| 审批后低风险动作 | 通过 | 工具级 fake desktop service 覆盖点击、输入后的截图观察和视觉分析链路；真实桌面写入动作不在后台自动执行 |
| 危险快捷键拒绝 | 通过 | 真实 smoke 验证 `Alt+F4` 被拒绝；工具权限测试也覆盖危险快捷键 `deny` |
| 敏感目标拒绝 | 通过 | 策略测试覆盖敏感进程、敏感窗口和全屏截图拒绝 |
| 失败收口 | 通过 | 桌面证据链、断路器和工具执行测试覆盖失败不会连续盲操作；本轮相关包回归通过 |

## 本轮验证

执行日期：2026-05-27。

执行命令：

```powershell
go test -count=1 ./internal/desktop ./internal/tools ./internal/app ./internal/harness
$env:ALARIC_DESKTOP_SMOKE='1'; go test -count=1 ./internal/desktop -run TestDesktopSmokeReadOnlyWindows -v
go test -count=1 ./internal/goal
```

结果：

- `internal/desktop`、`internal/tools`、`internal/app`、`internal/harness` 均通过。
- 真实 Windows 只读 smoke 通过；截图只在测试内存中验证 PNG 元数据和解码结果，未落盘。
- `internal/goal` 回归通过；本轮验证中发现并修复了 Goal 调度器在运行窗口内可能重复入队同一 Goal 的并发问题。

## 人工演示说明

发布演示时可额外打开记事本或专用测试输入框，手动批准一次低风险 `type_text` 或 `click`，再观察动作后截图和审计事件。该演示需要明确用户授权，不作为后台自动 smoke 执行，避免在用户当前桌面误输入。

敏感窗口演示优先使用策略单元测试或安全的模拟窗口标题/进程名，不建议在发布验收中截取包含隐私的真实窗口。

## 发布结论

桌面能力发布前留档已完成。当前剩余工作不再包含桌面基础闭环或桌面发布前人工留档；后续只保留可选的现场演示步骤。仍未完成的产品优化项是 i18n 逐组件替换和快捷键自定义面板。
