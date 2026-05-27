# P3 第六轮执行设计

## 目标

P3 前五轮已经完成外部 trigger、本地 runner 灰度证据、cloud runner 接入前门禁、release preflight summary 和当前计划入口收敛。长期方向复盘后，第六轮优先选择低风险的 **Release/Health preflight UI 消费**。

本轮目标不是新增发布能力，也不是自动发布，而是把后端 `/api/release/checklist` 已经返回的 `preflight` summary 接到现有 Health/Release 面板，让用户不用拼读多处 checklist、runner、cloud gate 和敏感扫描信息，就能快速判断当前是否可以继续验收、需要先修哪个阻断项。

## 当前源码依据

- 后端 `/api/release/checklist` GET、同步 POST、异步 job 轮询已经返回 `preflight`。
- 前端 release 类型当前只定义 `checklist`、`counts`、`job_id`、`status` 和 `error`，尚未声明 `preflight`。
- `frontend/src/components/inspector/useHealthStatus.ts` 已集中拉取 `/release/checklist`，适合作为 preflight 数据进入 Health/Release 面板的单一入口。
- `frontend/src/components/inspector/release/ReleaseChecklistPanel.tsx` 是现有 release 面板展示入口，优先复用，不新增平行页面。

## 执行原则

1. 不改变 release checklist 后端行为；本轮只消费既有 `preflight` 字段。
2. 不把 preflight 变成自动发布开关；它只作为只读判断和下一步提示。
3. 不展示真实凭据、环境变量值、Bearer value、cookie、完整 shell 输出或私密路径。
4. 优先复用现有 Health/Release 面板、i18n、状态色和按钮风格，不新增独立高可见入口。
5. 每个切片都必须能用前端 lint/build 和浏览器 smoke 验证。

## PV03-P3-17 Release/Health preflight UI 消费

### 范围

把 release preflight summary 作为 Health/Release 面板的一部分展示。展示内容应足够克制：只呈现 overall、required、failed、local runner、cloud runner、secret scan 和 recommended next action，不展开原始命令输出或完整审计包。

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-17A | preflight summary UI readout | 已完成第一版：前端类型声明 `preflight`；`useHealthStatus` 保存 GET、POST、job poll 返回的 summary；Release 面板展示 overall、required、failed 数量或失败项、local runner、cloud runner、secret scan 和 recommended next action | `npm run lint`；`npm run build` |
| PV03-P3-17B | preflight summary empty/running states | 已完成第一版：未运行、pending、running、skipped、blocked、failed、passed 都有可读状态；没有 `preflight` 时保持旧面板可用；local runner skipped、cloud runner blocked 和 secret scan failed 有解释性提示 | `npm run lint`；`npm run build`；定向组件 smoke |
| PV03-P3-17C | release preflight browser smoke | 启动本地 Web，确认 Health/Release 面板能显示 preflight 摘要；页面不白屏、不溢出、刷新后可恢复；浏览器 console 无新增 error；可见文本不包含真实 API key、token、cookie 或 Bearer value | 前端 build；本地 Web browser smoke；敏感信息扫描 |

### UI 展示边界

- 展示状态摘要，不展示原始 JSON。
- failed checks 最多先展示 ID、标题或短摘要；若失败项过多，优先显示数量和前几项。
- cloud runner blocked 只说明接入前门禁未满足，不阻塞本地基础验收。
- local runner skipped 只说明当前仍默认关闭，不作为基础验收失败。
- secret scan failed 必须明显标出为阻断风险，但不展示命中的具体敏感值。

### 暂不做

- 不新增真实 cloud provider 调用。
- 不上传代码、diff、审计包、shell 输出或凭据。
- 不默认启用 local runner。
- 不新增发布按钮、自动 tag、自动 push 或远端发布动作。
- 不重排所有 Health 面板，只补 Release/preflight 摘要消费。

## 推荐执行顺序

1. `PV03-P3-17A` 已完成：补类型、hook 状态和最小 UI 摘要。
2. `PV03-P3-17B` 已完成：补齐空状态、运行中、blocked/skipped 文案和兼容降级。
3. 下一步做 `PV03-P3-17C`：用真实浏览器跑 Health/Release 面板 smoke，并补进度记录。

## 第一轮建议切片

`PV03-P3-17A preflight summary UI readout` 和 `PV03-P3-17B preflight summary empty/running states` 已完成第一版。下一步优先执行 `PV03-P3-17C release preflight browser smoke`，用真实页面确认 summary 不白屏、不溢出、不泄露敏感信息。
