# Alaric VS Code 扩展

这是 Alaric 的本地 VS Code 扩展，用于在编辑器内连接本机 Alaric Web 服务，完成聊天、选区修复、代码解释、终端执行和 diff 预览。

## 功能

- **Chat 面板**：在侧边栏直接和本地 Alaric 会话交互。
- **选区修复**：自动带上文件路径、语言、选区范围、VS Code 诊断、建议验证命令和最近失败验证摘要。
- **代码解释**：解释当前选区或当前行，并结合诊断信息说明可能风险。
- **终端入口**：把同一套上下文发送给 `alaric --run`，适合直接走本地 CLI。
- **连接状态**：状态栏显示本地服务连接状态、API 地址和最近 session 摘要。
- **Diff 预览**：使用 VS Code 原生 diff editor 预览建议变更，并支持接受或拒绝。
- **建议验证**：根据当前文件类型在终端运行最小相关验证命令。

## 使用前提

- 本机已启动 Alaric Web 服务：

  ```bash
  alaric --web
  ```

- 默认 API 地址为 `http://127.0.0.1:9876`，可通过 `alaric.apiUrl` 修改。
- LLM provider 仍按 Alaric 主程序的本地配置读取；不要把真实 API Key 写入仓库文件。

## 常用命令

| 命令 | 快捷键 | 说明 |
| --- | --- | --- |
| `Alaric: Open Chat` | `Ctrl+Shift+L` | 打开侧边栏 Chat |
| `Alaric: Refresh Connection Status` | - | 手动刷新本地服务状态 |
| `Alaric: Fix Selected Code` | `Ctrl+Shift+F` | 用当前文件和选区上下文请求修复 |
| `Alaric: Explain Selected Code` | - | 解释当前选区或当前行 |
| `Alaric: Run in Terminal` | `Ctrl+Shift+R` | 在 Alaric 终端运行自定义 prompt |
| `Alaric: Run Suggested Validation` | - | 在终端运行当前文件建议验证 |
| `Alaric: Explain in Terminal` | - | 在终端里解释当前上下文 |
| `Alaric: Fix in Terminal` | - | 在终端里修复当前上下文 |
| `Alaric: Accept Suggested Changes` | `Ctrl+Shift+Y` | 接受当前 diff 建议 |
| `Alaric: Reject Suggested Changes` | `Ctrl+Shift+N` | 拒绝当前 diff 建议 |

## 配置

| 配置项 | 默认值 | 说明 |
| --- | --- | --- |
| `alaric.apiUrl` | `http://127.0.0.1:9876` | 本机 Alaric Web API 地址 |

## 本地验证

在扩展目录运行：

```bash
npm run compile
```
