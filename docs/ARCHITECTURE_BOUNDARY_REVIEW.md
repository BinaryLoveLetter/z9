# 架构边界稳定性复核

## 目标

A5 的目标不是为了“看起来更干净”做大拆分，而是确认核心模块不会被 Web 层、前端展示层或 provider 接入细节反向拖住。当前优先保证三件事：

- DB、provider、harness、runner、agent 这些核心包不能依赖 `internal/app`。
- runner 继续只面向执行抽象，不回头依赖 DB、provider 或 agent 编排。
- 前端 inspector 的大面板继续按数据聚合、展示组件和 release 面板拆边界，避免单文件重新膨胀。

## 当前结论

- 已新增 `internal/architecture` 边界测试，使用 `go list -json` 固定核心 Go 包依赖方向。
- `internal/db`、`internal/provider`、`internal/harness`、`internal/runner`、`internal/agent` 当前没有直接反向依赖 `internal/app`。
- 当前仍存在合理传递依赖：例如 `runner -> harness -> db`，以及部分共享类型经过 `vault/types` 拉到 provider 相关依赖。A5 第一轮先固定 direct import，暂不把传递依赖当作阻断项。
- `internal/app` 仍是最大聚合层，Web handler 文件体量偏大，但它作为外层组合层依赖 DB、provider、harness、runner、agent 是合理的。
- 前端 `ReleaseChecklistPanel.tsx` 仍偏大，当前属于中风险维护点；Run Details 相关组件已经拆成数据、helper、card、delivery、manifest、evidence 等边界，暂不需要继续拆。

## 风险清单

| 风险 | 级别 | 当前处理 |
| --- | --- | --- |
| `internal/app` Web handler 数量多，单个文件仍有 900 行以上 | 中 | 暂缓大重构；后续只在具体 handler 继续变化时按领域拆小文件 |
| `ReleaseChecklistPanel.tsx` 超过 700 行 | 中 | 暂缓；若后续 release health matrix 继续扩展，再拆 summary、matrix、cloud runner 子面板 |
| 核心包未来可能直接引入 `internal/app` | 高 | 已用 `go test ./internal/architecture` 固定 direct import 边界 |
| runner/provider/DB 边界被真实 provider 接入拖乱 | 中 | 当前边界测试禁止 provider/DB/runner 直接反向依赖，后续 provider adapter 应继续走独立 contract |

## 验证入口

- `go test -count=1 ./internal/architecture`
- `go test -count=1 ./internal/app ./internal/harness ./internal/runner ./internal/db ./internal/provider`

## 下一步建议

下一轮不要急着拆 `internal/app`。更稳的顺序是：

1. 先把边界测试纳入常用回归清单。
2. 再观察后续真实功能是否继续改动 `web_start.go`、`web_workspace.go` 或 `ReleaseChecklistPanel.tsx`。
3. 只有当同一文件继续承载多个方向的变化时，再做小切分。
