---
name: pmock-rpa-scripting
description: "Use when writing, editing, validating or debugging PMOCK RPA scripts in the desktop editor via pmock-cli MCP. Covers element selectors, conditional branches, nested loops, recording and device verification. 编写、修改、校验或调试 PMOCK 云手机 RPA 流程脚本时使用。"
metadata:
  short-description: "PMOCK RPA 节点选型与嵌套容器模块化"
---

# PMOCK RPA 流程脚本

目标是通过 `pmock-cli mcp` 产出可由 PMOCK 编辑器保存和运行的确定性流程模板。AI 只负责编写与验证，不参与定时运行。

## 连接与调用

在 PMOCK 桌面端打开目标流程，在「更多 → AI 协作」开启「允许 AI 操作」。沿用已有的 `pmock-cli mcp`。管理云端模板、下发定时任务时改用 `pmock-rpa` Skill。

下文用「组名 + 动作」简写调用。`editor edit` 表示调用 `pmock_rpa_editor`，顶层 `action` 为 `edit`；`screen act` 表示调用 `pmock_rpa_screen`，顶层 `action` 为 `act`。实际参数放在 `params`，不再套一层 `json`。

| MCP 工具 | 顶层 action | 示例输入 |
| --- | --- | --- |
| `pmock_rpa_editor` | sessions、info、get、compose、edit、validate、run、save | `{"action":"sessions"}` |
| `pmock_rpa_editor` | 查看 edit 的参数，不执行 | `{"action":"edit","describe":true}` |
| `pmock_rpa_screen` | observe、act | `{"action":"observe","params":{"sessionId":"e7"}}` |
| `pmock_rpa_screen` | act 的具体手势放在 params.action | `{"action":"act","params":{"sessionId":"e7","action":"tap","target":{"ref":"r12"},"record":true}}` |

示例中的 `e7` 和 `r12` 必须替换为实际会话和最新观察结果。编辑前用 `editor get` 的 `params.view:"outline"` 查看模块树；只读目标模块用 `view:"module",moduleId`，必要时才读默认完整流程，将协议示例中的操作对象依次放入 `params.ops` 数组。每个动作都可用顶层 `describe:true` 查询参数。用终端时，简写对应 `pmock-cli rpa editor edit --describe`、`pmock-cli rpa screen observe --session-id e7` 等命令。

切换设备、流程或重新开启协作后重新查询会话。遇到 `SESSION_PAUSED` 停止派发，等待用户恢复；`SESSION_CHANGED` 先重新选择并核对会话、流程和设备。接管结束或遇到 `STALE_REF` 后，用 screen_observe 重新完整观察当前页面，丢弃旧引用；局部观察和接管期间的观察都不能用于恢复操作。核对当前业务状态、画布和未决执行记录，只执行尚未完成的步骤。独立回放前另行核对起始条件；重新观察不能证明上一次操作未执行。超时、录制失败（`RECORD_FAILED`）或后续观察失败（`OBSERVE_FAILED`）时，动作可能已在手机执行，先核对屏幕和流程，避免重放。

自动修复回执中，`dispatchCount` 是已确认派发的回放次数，`repairs` 是修复次数。若有 `blockedBeforeReplay`，表示后续回放在派发前被拦截，先核实此前执行效果，勿重发。

遇到 `blockedBeforeReplay: REPLAY_START_UNVERIFIED`，保留原始失败步骤和 `dispatchCount`，先读回当前草稿和设备页面。`repairs: 0` 时不要假定修复已提交；若有 `collectionReview.preview`，它只用于预览。`repairs > 0` 时草稿可能已改，不能重复提交旧预览，也不能把修改成功算成回放通过。确认前次操作无重复副作用后，按已验证的导航路径恢复起点；使用 `appeared` 时先确认目标尚未出现，若指定 `from` 还须确认起点标记可见。无法确认就停止重试并报告。恢复后保留原页面断言和 `outputs` 完整回放，核对修复步骤确实执行、引擎成功、页面及输出均通过。

当 info 的 `run.expect` 包含 `appeared`，可在独立回放中使用顶层 `expect:{appeared:{text:"订单 A123 已完成"}}`。该标志须在派发前不存在、末屏出现，不能嵌入 allOf 或 anyOf。它只证明状态变化，仍需关联本轮输入。`MARKER_ALREADY_VISIBLE` 或 `EVIDENCE_UNAVAILABLE` 且 `dispatched:false` 时，先核实起始页和读屏证据，勿自动重试或降级成 visible。

若 `run.appearedFrom:true`，可用 `expect:{from:{visible:{text:"测试订单 A123"}},appeared:{text:"订单 A123 已完成"}}`。from 仅与顶层 appeared 搭配，每个候选必须包含正向可见条件。两项预检共用一次读屏；`START_STATE_MISMATCH` 表示起始页不符，未派发本次执行。先核实测试数据并安全恢复起始页，恢复查询保留原断言。旧端不支持时不要静默删掉必要的起始条件。

区分页面状态与本次操作的结果。只要求打开页面时，可核验页面特有标志；要求产生新结果时，先用已有观察辨认旧结果，再把等待本次结果的条件编入原生脚本，回放后核验同一条件或本轮输出。例如搜索订单时核对目标订单号，不能只看通用关闭按钮。若该订单原本就在页面上，需另找本轮更新证据；无法区分本次结果与旧结果时报告“未验证”，即使可见性检查通过也不交付为成功。末屏仍在加载时检查原生等待，勿重发业务动作补判。


只通过 MCP 阅读时，向 `pmock_docs` 传 `{"command":"pmock-rpa-scripting flow-protocol"}` 打开协议，替换末尾主题为 `node-selection` 或 `modular-patterns` 可查另外两页。

未发现桌面运行时或关闭客户端连接时，`describe:true` / `--describe` 返回 `schemaSource:"cli_snapshot", runtimeVerified:false`，仅供离线规划。连接后重新查询，以当前桌面端和会话能力为准。

动作参数放在 `params` 内，字段名区分大小写。收到 `INVALID_ARGS` 时用 `describe:true` 核对当前版本字段名，保留原有预览和断言要求。

首次连接时用 `describe:true` 核对所需参数，同一会话复用结果。旧版桌面端若不支持下述扩展，改用默认 get、文本 validate 和 act 返回的新屏幕，手动确认唯一性与预期状态；不要为补做检查而重放动作。

**跨会话恢复**：编排或修改后，用 `info` 记录已保存流程 ID、设备标识、`capabilities.recoveryFingerprint` 和当前阶段；另保留已有的 actionId、预算编号和 verificationId。重连先查 `info`。旧版缺字段、指纹为空、未保存草稿、流程或指纹不符时，先 `get` 核对实际步骤和分支，再对缺失部分重新预览。写入回复丢失时，即使指纹未变，也先核对目标节点，不能直接重发或沿用旧 previewId。指纹相同仅说明画布摘要一致；换设备要重新观察，旧元素引用不可复用。若 capabilities.combinedTaskRecovery 为 true，可用 info 同传 taskKind、authoringId、待核对的 actionId、原探索预算 explorationBudget 和原验证编号及断言；旧版按原编号分别查询。若 capabilities.scopedActionReceipts 为 true，首次 screen_act 即传原 authoringId 和独立 actionId；恢复须同传 taskKind、authoringId 和 actionId。仅 actionReceipt.taskMatched=true 表示归属匹配，不能证明业务成功。旧回执不能补认领，ACTION_CONFLICT 时核对原编号、流程、设备和任务，不换号重发。先处理 review_effects 或 reconcile_history，再核对动作；review_action 要求重新完整观察并核对实际业务结果，确认后省略 actionId 重新查询计划。任何回执都不能授权重发。带编写编号的回放若返回 ACTION_REVIEW_REQUIRED（仍有未决动作）或 CHECKPOINT_UNAVAILABLE（记录不可核对），停止自动重试并核对原设备和记录；不能省略编号或更换任务规避。未决先检查设备，不凭指纹判定已保存或业务成功。

当 screen_act 返回错误时，优先读 structuredContent.action（旧版本或部分拒绝路径可能缺失）。outcome=unknown 或缺少回执时先用原 actionId 查询状态（如有），再只读观察设备和草稿，禁止直接重发或换 ID 重试。completedSteps 只计已确认的步骤；输入时完成一步可能只是点击聚焦，不能据此认定已输入。succeeded 只表示手机动作成功，遇到 OBSERVE_FAILED 重新观察，遇到 RECORD_FAILED 核对草稿，不要重复动作。failed 仍可能部分执行；not_dispatched 仅说明本次未派发，修正前置条件后再决定下一步。业务成功须另验收。


## 硬约束

- **禁止等待时间。** 不用 `type:99` 且不带 `condBox` 的固定等待；所有状态等待都用“等待元素”节点。没有可观察目标时，先调整流程或选择下一稳定状态元素，不能退回固定延时。
- **禁止固定坐标。** 点击、双击、长按、滑动、拖动只用元素条件定位（`posType:1` + `condBox`）；禁止 `posType:2` 固定坐标和 `posType:3` 随机范围坐标。`screen act` 必须使用最新 `ref` 或元素 `target`，滑动还要配合方向。
- **模块必须是独立容器。** 每个命名模块都由 `wrap_loop` 创建成独立 `type:1000` 循环容器，并嵌套在 `[主流程]` 或父模块容器内；不能用步骤名前缀代替容器。
- **结构节点用专用操作。** IF 用 `add_if`（`type:101`），循环用 `wrap_loop`（`type:1000`）；不要用裸 `add_step` 手工拼条件或循环内部结构。

支持动作后置条件的桌面端可在 `editor compose` 的普通动作上写 `expect: {visible: {id: "app:id/results"}}`，编译为紧跟该动作的原生等待元素节点。先用 `params.dryRun:true` 核对预览；旧版报 `unknown field expect` 时改为显式 `wait`。`screen act` 的 `expect` 仍只校验实机，录制时不会自动补等待。

## 工作顺序

1. **确认会话与设备。** 先调用 `editor sessions`；有多个会话时明确使用哪个 `sessionId`，再用 `editor info` 确认流程、手机和屏幕尺寸。
2. **先设计模块容器树。** 对非平凡流程，先列出 `[主流程] → 各模块 → 子模块` 的嵌套关系，以及每个模块的进入状态、负责结果、退出状态、失败策略。每个模块都规划为独立 `type:1000` 容器，不能只做名称分段。
3. **按需查表。** 常用动作直接录制。遇到陌生节点、字段或嵌套结构才按末尾索引查对应参考，同一会话复用已读内容。
4. **观察后操作。** 首次 `screen observe`，随后直接复用 `act` 返回屏幕的新 ref；仅无新屏、页面另有变化或引用过期时补观察。手势传 `requireUnique:true`，不唯一时收紧条件。例：`{"action":"act","params":{"action":"tap","target":{"ref":"r12"},"requireUnique":true,"record":true,"expect":{"anyOf":[{"visible":{"id":"com.shop:id/list"}},{"visible":{"text":"暂无结果"}}]},"timeoutMs":5000}}`。也支持 `gone`、`allOf`。expect 只验证真机状态，模板需要等待时另加等待元素节点。查看末尾 JSON 的 dispatched、actionSucceeded、recorded、observed、expectationMet；超时也可能已录制，禁止盲目重放。
5. **搭容器骨架、填模块。** 按容器树创建骨架：先在当前作用域录制或添加模块内普通步骤，用 `wrap_loop` 封装成模块容器；单次模块使用 `boxType:1`、`timesRange:["1","1"]`。再把同层模块容器封装进 `[主流程]` 或父模块容器，最后在模块内部补 IF、子模块和变量。
6. **校验再试跑。** 用 `editor validate` 传 `params.format:"json"`，按 issues 的 stepId 和 suggestion 局部修复；唯一性仅针对最近观察，其他页面需另行验证。通过后再 `editor run`。试跑失败时看返回的失败屏幕，修最小模块后重跑；结构合法不等于流程可用。
7. **交付。** 说明模块容器树、节点选型、变量、校验与真机试跑结果。保存用 `editor save` 并等待用户在编辑器中确认；用户拒绝时报告结果，不要重试。

## 节点选择规则

- **手势只定位元素。** 点击、双击、长按、滑动、拖动必须用元素条件；不能用固定坐标、比例坐标、随机坐标范围或屏幕尺寸换算坐标。无法稳定定位时先观察、修正选择器或等待元素。
- **相似节点必须区分。** 点击 ≠ 输入，滑动 ≠ 拖动，关闭 APP ≠ 页面返回，获取元素 ≠ 文本提取，开启 APP ≠ 安装 APP。
- **录制结果也要满足硬约束。** `screen act` 的录制只覆盖点击、双击、长按、滑动、输入、按键、APP 操作和等待元素；其他节点用 `editor edit` 的 `add_step` 时必须知道当前协议字段，不能臆造动作码。

## 模块化规则

- **每个模块必须有独立容器。** 模块的步骤只能放在自己的 `type:1000` 容器 `actions` 内，不能和其他模块混在同一容器里。单次模块也用容器，参数为 `boxType:1`、`timesRange:["1","1"]`。
- **全部模块嵌套在 `[主流程]`。** 先建立 `[主流程]` 父容器，各顶层模块嵌套其内；需要子模块时，在父模块容器内继续嵌套。不能把所有模块平铺成顶层长链。
- **容器名就是模块名。** 容器名使用稳定前缀，如 `[入口]`、`[守卫]`、`[导航]`、`[主循环]`、`[单条处理]`、`[收尾]`。步骤名保持同一模块内一致，但名称不能代替容器。
- **一个模块只负责一个可验证的状态转换。** 例如“启动并进入首页”“清理可选弹窗”“搜索并进入结果页”“逐条处理列表”“返回桌面”。不要让一个模块同时做导航、业务操作和异常恢复。
- **不能跨容器连线。** 分支和循环只能指向同一作用域内的步骤；模块之间由父容器中的顺序衔接，不依赖跨层跳转。
- **重复动作必须收进真实循环。** 同一段序列出现两次以上时，用 `wrap_loop` 建立单一循环体；单条处理应只包含“一条数据”的动作和推进逻辑，并嵌套在主循环容器内。
- **守卫集中在模块边界。** 可选弹窗、广告、登录状态、权限提示、空列表等，应在独立守卫模块内统一处理，不要散落在各业务步骤之间。
- **当前 MCP 没有可调用的子流程/include 节点。** 不要臆造 PMOCK 不支持的步骤类型；模块复用通过容器契约、变量和模板文档实现。

## 录制与选择器

- 优先复用最近响应中的有效 `ref`，缺失时才 `screen observe`；点击、双击、长按必须带元素 `target`，滑动必须带滑动区域 `target` 和 `direction`，等待必须带等待元素 `target`。不要使用 `{x,y}`、固定 `from/to` 或坐标范围。
- 屏幕没有可用节点时，先看截图确认页面并重新观察、等待目标元素出现，或改用可定位的页面状态；**不得降级为坐标操作**。如果页面确实没有可访问语义，停止并说明阻塞原因。
- 录制动作会保留工具生成的选择器。优先稳定属性：`resource-id`、`content-desc`、可复用的文本；能用 `LIKE` 时不要用脆弱的精确 `EQ`。
- 避免按 `index` 定位；避免依赖会变化的数字、时间、用户名等动态文本。
- 输入内容用流程变量 `${name}`，通过 `set_params` 声明；不要把账号、关键词或数量硬编码进多个步骤。
- 录制若自动插入等待时间，必须删除或改成等待目标元素；跨 App 或页面切换时，用等待元素确认新页面已就绪。

## 流程协议要点

- 等待只使用 `type:99` + `condBox`；`type:99` 不带 `condBox` 就是等待时间，禁止生成。
- 点击、双击、长按、滑动、拖动必须使用 `posType:1` + `condBox`；`posType:2` 和 `posType:3` 禁止生成。
- 每个模块、循环体都必须是独立 `type:1000` 容器，通过 `compose` 自动创建或用 `wrap_loop` 创建；普通步骤不能手工改成循环。
- IF 的每个 case 走 `condList[i].ifOk`，else 走 `ifFail`；IF 自身的 `ifOk` 不使用。
- `add_step` 的 `step.type` 是协议动作码，不是 `NodeType` 字符串。节点类型与场景见 [references/node-selection.md](references/node-selection.md)，协议结构见 [references/flow-protocol.md](references/flow-protocol.md)。
- `idx` 全流程唯一；`ifOk` / `ifFail` 指向同一作用域内的步骤；顶层 `headerIdx` 必须指向顶层入口。
- `condBox` 外层列表是 OR，内层列表是 AND。所有分支目标必须真实存在，否则 `editor validate` 会报错。
- 循环内不能跳到循环外；模块内不能跨容器连线；恢复逻辑也要留在同一作用域。
- 每次 `editor edit` 尽量批量提交相关改动，这样只产生一条撤销记录。

## 稳定性与安全

- 为真实运行中可能出现的状态加分叉：弹窗、广告、登录失效、权限提示、空结果、列表结束。
- 所有真实循环都要有终止条件；条件循环必须证明每轮会改变条件，或设置最大次数/外部计数保护。
- 对不可逆动作（发布、支付、删除、批量关注、安装/卸载、清空文件夹等）先征得用户同意；试跑时使用测试数据，并在不可逆动作前停下。
- ADB 命令、网络请求、邮件读取、2FA、文件上传/清理属于高权限或敏感节点，必须确认目标、凭据和副作用后才执行。
- `editor run` 会在真机上执行流程；没有用户授权时不要用它做有副作用的操作。
- 只有 `editor validate` 通过且 `editor run` 在真机成功后，才能声称流程完成。未试跑时要明确标记为“未验证”。

## 参考文件

- 选择具体节点、区分相似动作或判断某节点是否适用时，读 [references/node-selection.md](references/node-selection.md)。
- 设计模块容器树、拆分流程或处理弹窗/列表循环时，读 [references/modular-patterns.md](references/modular-patterns.md)。
- 使用 `editor edit`、IF、循环、变量，或处理校验错误时，读 [references/flow-protocol.md](references/flow-protocol.md)。

### editor compose：按模块编排

新模块优先用 `pmock_rpa_editor` 的 `compose`。先 `dryRun:true` 检查 `valid`、`issues` 和 `preview`，确认后同一请求改为 `dryRun:false`，只提交一次。`applied:true` 后用 `moduleId` 回读。不会自动运行或保存。旧客户端不支持时使用 `edit`。

```json
{"action":"compose","params":{"module":"进入个人主页","dryRun":true,"steps":[{"app":"TikTok","op":"start"},{"wait":{"desc":"Home"}},{"if":{"visible":{"desc":"Close"}},"then":[{"tap":{"desc":"Close"}}]},{"tap":{"desc":"Profile"}},{"wait":{"desc":"Edit profile"}}]}}
```

空画布自动创建 `[主流程]`，已有主流程时默认追加到内部。可用 `after`、`branch` 指定已有锚点。每步只给一个动作，元素使用 `id`、`desc`、`text` 或当前 `ref` 之一。支持嵌套 `module`、`loop` 次数循环（均带 `steps`）、`if.visible` 或 `if.variable`（带 `then`、可选 `else`）。用 `params.params` 声明新增参数，已有参数直接引用。终端：`pmock-cli rpa editor compose --describe`。


**已知页面、独立空画布（10 次请求，含回读）**：先确认 CLI 和客户端支持 compose。sessions 取新会话 → info 核对设备在线 → get `{"view":"outline"}` 确认 rootCount 为 0 → observe 核对起点 → compose 预览 → compose 写入一次 → get `{"view":"module","moduleId":"写入返回的 ID"}` 核对五步 → validate `{"format":"json"}` → run → observe。除 sessions 外均带同一 sessionId。任一步不符合预期即停止正常路径；写入结果不明先回读，禁止盲重试。run 会执行整张画布，须已获试跑授权。记录失败、重试、总耗时和运行耗时。

英文个人主页示例：起点和终点均需 Edit 与 Profile photo，进入编辑页仅等待标题，不修改资料。预览 valid:true 且 applied:false 后才将 dryRun 改为 false。

```json
{"action":"compose","params":{"sessionId":"e1","module":"个人主页往返验收","dryRun":true,"steps":[{"wait":{"text":"Edit"},"timeoutMs":8000},{"tap":{"text":"Edit"}},{"wait":{"text":"Edit profile"},"timeoutMs":8000},{"key":"back"},{"wait":{"text":"Edit"},"timeoutMs":8000}]}}
```

### 编辑器会话能力协商

读取当前会话 info 最后一行的 `capabilities: ` JSON（version=1）；切换会话后重新读取。只在 `compose.expect.visible` 列出目标字段时使用动作内联 expect，且只选一个字段。缺失声明、版本未知或字段不支持时，使用显式 wait 并先 dryRun；若 compose 本身不可用，改用已支持的 edit 操作。仅当 compose.expect.anyOf.visibleOnly 为 true，普通动作才可使用 {"tap":{"text":"下一页"},"expect":{"anyOf":[{"visible":{"text":"第 2 页"}},{"visible":{"text":"加载失败"}}]},"timeoutMs":5000}。只允许 2–8 个不同的 visible 分支；旧端如支持 waitAny 则改用显式 waitAny。等待结束后按状态分流，不能据此断言业务成功。备用点击默认要求单一 expect.visible；只有同时支持 compose.fallbackTap 和 compose.fallbackTapAnyOf 时，才可使用 expect.anyOf。多结果在旧端须用 if.visible 分流点击后接公共 waitAny；若不支持 waitAny，停止并说明限制。禁止内联 gone、allOf、嵌套组合和临时 ref。`screen.selectorQuality` 是静态风险提示，唯一性另看当前快照的 unique。

仅当 info 的 screen.recordExpectation 包含 visible 时，才可向 screen_act 同时传 `record:true, recordExpectation:true, expect:{visible:{desc:"Close"}}, timeoutMs:5000`。默认每个 visible 仅用一个字面量 id/text/desc。若 screen.recordCompoundVisible 为 true，可组合字段，如 `visible:{id:"demo:id/close",desc:"Close"}`，所有字段必须在同一控件上匹配。仅当 screen.recordExpectation 同时声明 anyOf 时，可录制 `expect:{anyOf:[{visible:{id:"demo:id/results"}},{visible:{text:"No results"}}]}`。每项沿用上述 visible 规则，限 2–8 个不同条件。录制保留全部候选，共用一个原生等待和超时。gone、allOf 与嵌套条件仅用于探索。满足后一起录入动作和原生等待，默认仍只录动作。EXPECT_TIMEOUT 或 RECORD_CONFLICT 时检查 dispatched 和画布，禁止盲目重发已执行的动作。

若 info 的 compose.compactPreview 为 true，已知编排内容且无需检查原生树时，预览与提交均传 compactPreview:true，省去 preview 子树。仍须检查 valid、issues、动作范围及节点增量。诊断仍可能含业务数据。需要逐节点审阅时省略该字段重新预览，使用新凭据。

当 info 的 compose.previewId 为 true，先 dryRun:true，确认 valid 后以相同参数及返回的 previewId、dryRun:false 提交。仅最近一次有效预览可用。网络重试沿用同一 previewId，不能移除保护重发。PREVIEW_EXPIRED 或 PREVIEW_CONFLICT 时先读回画布核对是否已写入，再决定是否需要重新预览。

局部修改：仅当当前会话 info 的 edit.dryRun、edit.previewId 均为 true 时，使用 edit({ops,dryRun:true})，核对 changes、issues 和 valid 后提交 edit({ops,previewId})。旧编辑器可能忽略 dryRun 直接写入，不要用写操作试探能力。edit 与 compose 共享最近一次有效预览，凭据不能跨操作类型使用；冲突时先读回，禁止去掉凭据直接重发。

独立回放：info.run.expect 支持时，在 run 传 `expect:{allOf:[{visible:{id:"app:id/results"}},{gone:{text:"Error"}}]}`。先在原生脚本内等待业务结束，再核验一次末屏。必须包含正向成功标志；仅 success=true 且 business=passed 才能判业务通过。unknown、unchecked、旧版文本或没有可核实证据都不能算通过。

列表验收：先检查 info.run.outputs 是否支持相应操作。数量和唯一性分两条传，例如 `outputs:[{stepId:"collect",field:"rows",exactItems:3},{stepId:"collect",field:"rows",uniqueBy:"id"}]`。无结果用 `exactItems:0`，须实际写入空数组。`uniqueBy` 要求非空列表，逐行按自有字段严格区分类型，缺键、空白、null 或复杂值为证据不足，重复为失败。唯一性不证明采全。已知预期集合且 info.run.outputs 支持 exactKeys 时，使用 `outputs:[{stepId:"collect",field:"rows",exactKeys:{field:"id",values:[1,2,3]}}]`。预期键为 1–1000 个互异的非空白字符串、有限数字或布尔值；忽略顺序，严格区分类型，不接受重复行或集合外的键。

采集回放：仅当 info.run.outputs 声明支持时，给 run 传 `outputs:[{stepId:"collect",field:"rows",minItems:1},{stepId:"collect",field:"rows",path:[0,"count"],equals:3}]`。stepId 取实际执行节点 ID。标量严格相等，不自动解析字符串。可同时传 expect，全部满足才通过。OUTPUT_UNAVAILABLE 表示证据不足，OUTPUT_MISMATCH 表示结果不符。对于 writeSequence，`OUTPUT_MISMATCH` 时可用 `outputIndex` 定位断言，用 `writeEvidence.firstMismatchIndex` 定位该断言中首次不一致的写入，两者均从 0 起。若一列是另一列的严格前缀，位置为较短列的长度。证据不足时不返回差异位置；旧版缺少该字段时不可推断位置。报告不包含写入原值。

回放失败时若返回 `writeEvidence.observed`，`0` 表示能唯一定位节点但回执中没有该字段；`null` 表示无法可靠计数（例如节点不唯一）。缺少此诊断时也不能推断写入次数。

本版普通 run 只显示写入字段名和 [redacted]。请通过 outputs 核对实际值。重复完成事件或同字段多次写入无法唯一归因，按 OUTPUT_UNAVAILABLE 处理。

仅在编辑器声明 actionId 能力时，screen_act 可传唯一 actionId（1–64 位字母数字、下划线或连字符）。重连后用 session_info {actionId} 核对；state=followup_failed 时，deviceOutcome 是原设备动作回执，followupCode 是后续观察、断言、时间预算或录制错误。保留 REVIEW_REQUIRED，先只读核对设备和草稿；即使设备报告 failed 也可能部分执行，不重发。state=not_dispatched 表示原动作在派发前被拒绝，按返回码重新观察并修正前置条件；仅 dispatched=false 不足以推断原动作未执行。handler_completed 仅表示处理完成，仍须观察验证业务结果。REVIEW_REQUIRED、NO_RECEIPT 时先核对现场，不得换 ID 盲目重发。相同 ID 仅允许同一设备、流程及相同参数。新回执忽略 JSON 对象字段顺序，数组顺序须一致；旧回执若发生冲突，先用 session_info 核对。

引用只在当前编辑器最近一次成功观察中有效，重连、重启或切换编辑器后重新观察。把 r 后的数字当作不透明编号，不假定从 1 开始。

增量观察：session_info 的 screen.since 为 true 时，observe 可传 since（上次 screen# 的整数）。仅当返回头有 since= 时，按位置保留未改行，按 nodes 调整总行数，从 firstRef 连续重编所有行号，覆盖返回的变化行；旧 ref 全部失效。否则使用完整新树。changed=0 只说明压缩描述一致，不证明业务成功。

当 screen.repairHints 可用时，在修复前观察目标页并同时传 pageMemory:true、matchCanvas:true，版本按下方 screen.autoAppVersion 规则处理。相同设备、版本和页面的另一脚本用同样选项观察，可获得最近七天内独立复验通过并由当前全屏唯一 ID 重新确认的 repairHints 引用。仅作候选，核对意图后预览，不自动执行。

恢复会话时查看 session_info 的 capabilities 行中 compose.libraryCatalog.entries 的 libraryId、id、version、inputs；truncated 为真时目录不完整。仅复用来源已知的模块，签名本身不能证明业务行为。确认 compose.sessionLibrary 后，可在带 library 的请求中显式指定 libraryId:"catalog.v1"。成功写入后，同一编辑器运行器可只传 libraryId、module 和 steps；单纯预览不登记。定义不可覆盖，变更时换新编号；新会话重新提供定义。只缓存可复用的定义，敏感数据不要写入定义。使用 libraryId 时，所有模块（包括本次未调用的模块）都要使用稳定定位，不能保存屏幕临时 ref。
提交前检查整包依赖，包括未调用模块和条件分支中的版本、参数转发及循环依赖；定义顺序不限。确认 compose.library 后，可在同一请求中用 library:[{id:"search",version:2,inputs:["term"],steps:[{input:{arg:"term"}}]}] 定义模块，在 steps 中多次用 {use:"search",version:2,with:{term:"甲"}} 调用。每次展开成独立的原生模块，修改一份不会更新其他副本。
确认 compose.assign 后用 {assign:"${term}",as:"query",output:"global"} 创建原生字符串变量。每步只创建一个新名称，引用限参数、本次编排中已可见的输出及当前循环绑定；省略 output 为局部，parent 向上一层，global 全局。assign 不覆盖已有变量。同一 if（包括 if.read）的 then 和 else 可以分别用 assign 给同一新名称赋值。赋值后可跟零个或多个显式 wait，不能跟其他动作。两端必须同作用域且赋值本身均无 expect，不能引用自身。先 dryRun 确认支持，再在合流后复制结果，用共享复制节点的 writeSequence 核对每轮输出。确认 compose.append 后可先在循环外用 {assign:"|",as:"trail",output:"global"} 初始化，再在循环内读取 title 后用 {append:"${title}|",to:"trail"} 追加。目标必须是本次编排中已无条件初始化的全局字符串。只传后缀，不重复引用 trail。追加不会转义分隔符或去重；仅在输入不含分隔符时按分隔符解析，实机核对每次写入及最终全局值。each.element 或 each.from 可能为空，在循环内使用本轮赋值，不能假定循环外必有值。
确认 compose.read 后用 {read:{id:"demo:id/title"},field:"text",as:"firstTitle"} 生成原生取值节点。field 支持 text、content-desc、checked、selected、enabled。固定页数采集在同一模块内按页使用独立变量，翻页动作加 expect.visible 核对新页标记，再读取 secondTitle。每页分别验证输出；循环内同一变量不能视为数组追加。
确认 compose.readOutput 后，read 可指定 output:"parent"（向上一层）或 output:"global"（全局），省略则留在当前容器。只导出最终值，不会累积每轮结果；需保留每条数据时不可用单个输出变量代替列表。
确认 compose.readItem 后，each.element 的 as:"card" 可在循环内用 {read:{item:"card"},field:"text",as:"cardText"} 读取当前元素自身属性。不能与其他定位条件混用，不能读取子元素或自动追加数组。

复用当前画布：session_info 声明 screen.matchCanvas 后，修改或修复时可在 observe 中传 matchCanvas:true。canvasMatches 最多返回 12 个经当次全屏 XML 唯一匹配的 {stepId,ref}，仅含本次可见引用。每次替换整份提示（包括增量观察），空列表不能证明元素消失。提示不授权执行，也不证明业务成功。
修改已保存脚本时，先在目标编辑器打开原模板。若支持 screen.matchCanvas，把 matchCanvas:true 合并到首次 screen_observe；按目标 stepId 查找当次 ref，核对当前包名、页面和动作意图，再沿用原步骤或预览局部修改。恢复会话、切换设备、应用升级或页面跳转后重新观察，禁止沿用先前的 ref。未命中时先检查局部范围、返回上限和全屏重名，不据此删除步骤或放宽原条件。涉及修复时，保留原始条件和业务断言，按预览差异提交，最后从约定起点独立回放。

局部观察：session_info 声明 screen.withinId 时，可传 withinId（完整 resource-id，精确匹配一个容器），与 since 可组合。scoped=true 仅展示该子树，不能据此断定其他区域元素消失。禁止同时传 image；找不到或不唯一时重新全屏观察。动作仍用全屏检查 requireUnique。

兼容性：CLI 对带 verificationId、expect 或 outputs 的 run/info 自动检查桌面端声明。EDITOR_CAPABILITY_MISMATCH 表示声明不兼容，EDITOR_CAPABILITY_UNKNOWN 表示探测失败。本次业务请求未派发；不能据此推断此前的执行结果。恢复连接或升级后核对原记录，禁止删减断言或换编号绕过。

独立验收：session_info 的 run.verificationId 为 true 时，为每个验收样本选一个不含业务数据的 verificationId（1–64 位字母数字、下划线或短横线），与 outputs 或 expect 一起传给 run。仅对可安全重放的流程执行。确认业务不符后沿用原编号和成功条件，修改画布后最多再试两次。NO_PROGRESS 表示画布重复，REPAIR_LIMIT 表示用完次数，REVIEW_REQUIRED 要先人工或独立核对结果，VERIFICATION_CONFLICT 要检查流程、设备与断言。禁止换编号绕过。run.durableVerification 为 true 时使用随机 UUID，同一系统用户在本机重启编辑器后沿用原编号。CHECKPOINT_UNAVAILABLE 表示本次未发出，先恢复存储；未决记录必须核对，禁止跨机器盲重试。旧版仅会话内有效。

验收范围：先读 info.run.verificationScope。runner 表示未保存草稿，只能在当前执行器中核对；关闭、重建或另存后先核对原执行记录，不能换编号重派。flow 表示已绑定流程 ID，仍需匹配设备、原断言和当前画布。旧客户端未声明范围时，不假定未保存草稿可以跨窗口恢复。

中断恢复：若 run.statusViaInfo 为 true，使用 editor 的 info 动作传原 verificationId、expect 和/或 outputs，只读查询。仅 currentVerified=true 表示当前画布通过。lastState=passed 但 matchesLast=false 时先比对版本；unknown 或 not_found 均不能证明未执行。blocked=null 仅表示编号没有触发重放限制，仍需检查安全性与前置条件。

仅在 info 声明 screen.stepBudgetMs 为 true 时，可为 screen_act 传 stepBudgetMs（整数 1–60000 毫秒）。从动作开始计时，目标复核、焦点确认、后续观察与 expect 共用剩余时间。timeoutMs 仍单独限制动作后的 expect。收到 STEP_TIMEOUT 时先核对 structuredContent.action 的 completedSteps 和 outcome，再重新观察，禁止盲目重派。已下发的写操作仍等待回执，实际用时可能超出预算。该参数只用于探索，不会写入原生脚本。

探索时若 screen.guardProgress 为 true，每次 act 传 guardProgress:true，先观察再操作。OBSERVE_REQUIRED 要重新观察；NO_PROGRESS 表示即将第三次进入同一段路径，当前动作未下发，检查弹窗、应用状态或改用其他入口。检测仅覆盖当前编辑器内连续 1–4 步的重复路径，动态 XML 可能干扰识别，不能据此判定业务成功或安全重试。

任务分流：若 run.recoverTaskKind 为 true，遗失类型时先单独传 authoringId 给 info。已绑定的任务会返回原 kind；未返回 kind 时先核实需求。run.recoverTaskEvidence 为 true 时，requiredEvidence 可提示原任务需核对页面（screen）、输出（output）或两者（screen_and_output）。缺字段时按未知处理，提示不能代替原断言或回放证据。taskKindMismatch 表示传入类型不符，以原类型核对。requiresOriginalCriteria 时需找回原断言，不能按空判据重跑。若 run.scopedTaskKind 为 true，首次预检就同传 authoringId、taskKind 与成功判据；这会在本地固定该流程、设备和编写编号的任务类型。若 run.scopedCriteria 为 true，带编写编号的预检还会固定 expect 和 outputs 的摘要。CRITERIA_CONFLICT 表示判据与原预检不符，先核对原需求，恢复原判据后再运行，不要换号重试。TASK_KIND_CONFLICT 时按原类型恢复，不换编号绕过对比。旧回放无法推断原类型，首次绑定前核实用户原需求。info 的 run.taskKinds 可用时，按需求传 taskKind=create、modify、repair 或 optimize 查询计划，恢复时附原 verificationId 和断言。next 优先于通用 plan。inspect_existing_canvas 要先核对已有工作；review_effects、reconcile_history、review_revision、review_limit 都需核对证据再继续；validate_repair 先重新校验。优化必须保留同条件基线并对比。独立回放通过后 next=compare，comparison.outcome=unmeasured 表示编辑器没有成对性能证据。用相同设备、输入、业务断言和统计口径对照原脚本与新脚本，保留失败样本；缺基线时报告未测，不能把 currentVerified 当作性能改善。旧端缺少 comparison 时同样处理。在 PMOCK 源码工作区可按 docs/rpa-agent-evaluation.md 第 55 项用 node scripts/rpa-script-comparison.mjs <记录.json> 比较单脚本回放耗时，按第 55 项在矩阵同目录保留逐次回放的 <trace>.json（含原始 CLI 输出对象和退出码），核对原始证据和 outcome；退出 0 也可能变慢。查询不操作设备，也不代表业务验收通过。

探索预算：若 screen.explorationBudget 可用，每次 observe 和 act 传相同的 explorationBudget，例如 {"id":"route_1","maxCalls":40,"maxMs":180000}，用独立 info 请求传该对象查询余额。首次探索请求开始计时，含失败调用；超限停止并记录原因，禁止换编号绕过。默认限当前编辑器实例，不中止已下发的动作。若 screen.durableExploration 为 true，首次请求起使用唯一 UUID 并在 explorationBudget 中持续传 durable:true，本机同系统用户重启后先用 info 查询原预算，停机时间计入耗时。CLOCK_ROLLBACK 或 CHECKPOINT_UNAVAILABLE 时停止并核对时钟或存储。额度记录不能证明设备操作成功。

当 run.outputPlan 可用时，结构有效且带输出判据的任务预检会返回 outputPlan。按 byStep 中的 stepIndex（画布顶层位置，从 0 开始）为各模块安排输出检查，checks 是对应的 outputs 下标，包含嵌套步骤；unbound 列出全部未找到的下标。一次核对所有缺失引用。没有返回该计划时先检查结构和判据。绑定只说明步骤存在，不能证明分支执行或结果正确。

若 info 返回 outputBinding.code=OUTPUT_STEP_NOT_FOUND，按从 0 开始的 outputIndex 核对 outputs 对应的步骤引用。面板序号从 1 开始。先核实画布和业务目标，再用原任务编号重新预检；保留已有成功标准，优先处理未决操作与回放历史。

若 run.preflightCriteria 为 true，先从业务目的提取可见成功标志和明确输出约束，随 taskKind 传给 info 预检。带 authoringId 和业务判据时，编辑器可在当前流程、设备和任务下登记任务类型、判据及证据类别的本地摘要，不操作设备或修改画布。只查询任务进度时省略判据；恢复验证时沿用原任务编号及原始判据，不能用新编号绕过冲突。每个可选成功路径都要有可见证据，不能仅凭加载消失判成功。criteria.configured 仅说明已配置且断言语法通过，不能替代独立 run；正式验证沿用相同的 expect 和 outputs。

若返回 ACTION_REVIEW_REQUIRED，向用户提供原 authoringId 和已知操作上下文，请用户在原流程、原设备的 AI 协作面板暂停协作，输入任务编号并核实全部未决影响。无法逐项确认时取消。人工核对只解除该项回放限制，不证明业务成功，也不允许重发原动作。用户恢复协作后重新观察设备，查询任务进度并检查其他阻断原因。

编排列表时检查 info.compose.each；支持时按 references/flow-protocol.md 使用 rows 或 element。分页、去重和退出条件须单独规划。

元素循环默认仅一次。需要多次时检查 info.compose.elementMaxItems，显式传 maxItems，不要假设自动遍历全部结果。

动态列表先检查 info.compose.each 是否包含 from。用 each.from 引用数据源，避免将变量表达式作为单行 rows 传入。

回放失败时读取可选 diagnosis.next。inspect_step：按 stepId 检查失败节点；inspect_engine：检查引擎终态；reconcile_execution：先核对原执行记录，不自动重放；inspect_write：检查生产节点是否执行、是否重复写入和字段路径；compare_collection：按 outputIndex 核对列表范围、停止条件和去重；compare_value：核对来源与类型；compare_screen：核对末屏与预期；inspect_capture：检查采集通道。保留原验收条件。旧版无 diagnosis 时按 code 定位。


修复建议的 update_step.expectedCondBox 是诊断时的定位快照。预览与提交须原样保留；SELECTOR_CHANGED 表示原条件已变化，丢弃建议并重新观察，禁止删除前提后重试。

session_info 声明 compose.eachFromCount 后，已知输入条数时可在 each 同级传 count，例如 `{each:{from:"terms"},count:5,as:"term",steps:[{input:"${term}"}]}`。count 仅适用于 each.from，整数 1–10000，表示固定次数，不是上限；未知条数不要猜测，须通过结果断言核对完整性。

若 session_info 声明 pageMemory，screen_observe 可选 pageMemory:true，按流程、设备和规范化全屏内容识别历史页面。seen 仅表示见过，仍使用本次 ref 重新判断页面与业务状态。new 需重新分析，unavailable 时按普通观察处理。

pageMemory.routes 最多返回 8 条历史点击提示。开启页面记忆后，仅使用唯一资源 ID 的 ref 点击并通过 expect 才能学习跳转。提示中的 ref 来自本次观察，destination 是历史目的页摘要；先核对业务意图，再用 expect 验证实际结果。冲突路径停用。

若 session_info 声明 routeTo，可传 screen_observe {pageMemory:true,routeTo:目标页的历史 key}。pageMemory.plan 的 hint 仅给出当前 ref、预期下一页 next 和预计 hops（最多 5 步）。逐步确认业务意图及 expect，到达后重新观察并核对 next，偏离时停止沿用原路径。at_goal 只说明页面摘要相同。no_hint、limited 或 unavailable 时按常规探索处理。

若 session_info 声明 appVersion，已知应用构建版本时在每次 pageMemory:true 观察中传相同 appVersion（如 2.1.0+47）。版本变更后从新页面重新学习，不能混用旧版目标 key。仅当 session_info 的 screen.autoAppVersion 为 true 时，pageMemory:true 省略 appVersion 才会查询当前设备的已安装版本。查询失败或超时返回 unavailable，仍可使用当前观察；不使用旧历史。自动识别与显式版本的历史互相隔离，同一任务保持一种方式。旧宿主未声明该能力时，省略版本使用未分版历史，不可据此确认当前构建。


### 定位失败后如何修复、复验和恢复

1. 先看本次完整 flow_run 的执行记录。带 verificationId 的执行丢失回复时，若 run.statusViaInfo 为 true，用 editor 的 info（session_info）同时传原 verificationId 和原 expect、outputs 中使用的全部断言查询。旧版本无法查询时，先核对原执行记录。遇到 REVIEW_REQUIRED、EXECUTION_UNCONFIRMED、执行结果未知或记录与设备不符时停止派发，保留原记录核对；即使有 repairPreview，也不能靠换编号、去掉 verificationId 或直接点手机绕过限制。
2. 只有明确失败且返回 repairPreview 时才考虑路径修复。核对失败步骤、所属应用、业务对象和唯一命中证据。保留同一响应里的 rollbackPreview 供撤销，不把含业务文本的定位条件写入普通日志。没有逆操作的旧版本先保留原步骤并确认可恢复，不能假设支持自动撤销。
3. 将 repairPreview 作为 flow_edit 参数预览。检查只修改目标步骤的失效路径，再用原 ops、刚返回的 previewId 和 dryRun:false 提交。遇到 SELECTOR_CHANGED、预览过期、用户接管或提交结果未知，先回读画布，不能覆盖人工修改或盲目重交。每次有实际改动才允许复验，同一任务最多两次修复。
4. 仅在允许重复执行、初始状态已恢复且执行记录允许重试时，沿用原 verificationId（若有）和全部原成功条件完整独立回放。不得降低断言标准。核对执行步骤、业务输出和最终页面；编辑成功或引擎完成都不能单独作为交付依据。真实提交、购买等不可重复操作不得自动重放。
5. 已知复验失败且应放弃修改时，按修改的逆序使用对应 rollbackPreview。每次重新 flow_edit 预览、核对并用新 previewId 提交，回读定位确认还原。撤销只恢复画布，不会撤回设备动作。结果未知先核对；人工冲突保留现场。成功后报告验证范围、修改步骤、未测分支和剩余限制。

修复预览：当 info.edit.repairByTicket 为 true 时，使用 flow_run 的 repairPreview.repairBase，先传 {repairBase,dryRun:true}，核对预览后传 {repairBase,previewId,dryRun:false}，两次都省略 ops。REPAIR_SPEC_CHANGED 时停止并核对原建议。仅当旧版支持 info.edit.repairBase 但不支持 repairByTicket 时，首次 flow_edit 必须完整传入 flow_run 返回的 repairPreview（含 repairBase）。REPAIR_CONTEXT_CHANGED 表示原诊断已过期，重新核对画布和设备，不得移除字段绕过。提交使用原 ops、previewId 与 dryRun:false。

CLI 对带 repairBase 的编辑检查桌面端声明；省略 ops 时还需声明按编号编辑。遇到 EDITOR_CAPABILITY_MISMATCH 或 EDITOR_CAPABILITY_UNKNOWN 时，核对桌面端及原诊断，不得删除 repairBase 绕过。

按编号提交修复丢失回复时，仅在原编辑器实例、原设备和提交后画布仍匹配时，原 repairBase、previewId、dryRun:false 可取回已登记回执。REPAIR_CONTEXT_CHANGED 需核对当前画布，不得据此判断操作从未生效。此规则只适用于编辑提交，不允许自动重派设备回放。

修复提交回复丢失时，优先检查 info.edit.repairStatusViaInfo。支持时单独用 info 传原 repairBase，只读核对。仅 repairState=applied 且 previewId 匹配原提交时确认本次编辑生效，不代表业务回放通过。proposed 仅说明当前建议仍匹配且未查到提交回执；unknown、context_changed、旧版无该字段或编号不一致时核对画布与历史。这些状态都不能证明未曾执行，禁止据此自动重派。

使用 CLI 或其 MCP 时，按编号提交请明确传 sessionId、repairBase、previewId、dryRun:false 四项。传输失败且调用未取消时，客户端最多在同一桌面实例自动只读核对一次（5 秒内）。返回 repairState=applied、原 previewId、dispatched=false 表示通过查询确认编辑，dispatched 仅指查询本身。仍需按原条件独立验收业务。REVIEW_REQUIRED 时停止自动操作。直接查询 info.repairBase 也会检查旧端是否声明支持。

分页采集验收：事先知道目标记录时，从需求或独立测试数据取得主键清单，不能用脚本本次输出反推期望。对最终汇总数组使用 outputs:[{"stepId":"collect","field":"rows","exactKeys":{"field":"key","values":["a","b","c","d"]}}]。两页 [a,b]、[b,d] 虽有四行却重复 b 并遗漏 c；[a,b]、[c,x] 虽有四个不同键却采错 d。两者均不得交付为成功。顺序有业务意义时另验顺序。未知全集时，uniqueBy 和数量只能证明局部约束，需额外核对独立总数和终页证据；不可声称已完整采集。

标题和价格必须一一对应时，先确认 info.run.outputs 包含 orderedRows，再用独立预期核对同一行的多个字段，例如 `outputs:[{"stepId":"collect","field":"rows","orderedRows":[{"title":"A","price":3},{"title":"B","price":5}]}]`。要求步骤成功且只写一次数组；允许同名商品，数值 3 与字符串 "3" 不相等。空结果用 exactItems:0。

排行榜、时间线等顺序敏感的结果使用 outputs:[{"stepId":"collect","field":"rows","orderedKeys":{"field":"key","values":["a","b"]}}]，按独立预期逐行匹配 1–1000 个不同主键，保留类型。先确认桌面端 info.run.outputs 声明 orderedKeys；不支持时不能降级为 exactKeys。无序集合仍用 exactKeys。

循环中同一节点多次写入标量时，先确认支持 writeSequence，再用 outputs:[{"stepId":"read","field":"title","writeSequence":["A","A","B"]}] 核对独立预期的写入顺序和次数。写入记录不能证明最终数组或跨页采集完整。

动态列表探索：确认 session_info 支持 listProbe 后，单独用 screen_observe 的 listProbe 观察同一列表的重叠窗口（见 references/flow-protocol.md）。切换任务或查询必须 reset。fresh 不是 ref；停滞不能认定到底，终页标记不能证明采全。独立回放需另验输出。

编排滑动：确认 compose.elementSwipe 后，使用 {"swipe":{"from":{"id":"demo:id/lower"},"to":{"id":"demo:id/upper"}},"durationMs":400}。两端必须分别唯一命中不同元素；方向滑动仅用于探索。两台 Android 15 设备的原生双元素滑动曾误点起点，先在无副作用列表上独立回放。使用 expect.visible 或 expect.anyOf 验证新条目，各候选均须区别于两端。进入详情页时停止并报告失败。

确认 session_info 的 compose.compoundTarget 后，可用 {"tap":{"id":"demo:id/button","text":"Confirm"}} 同时精确匹配两个属性。id、desc、text 可组合，ref 只可单独使用。旧版请用唯一稳定引用，不可拆为多次点击。多个属性仍匹配多项时单目标动作拒绝编排。

点击备用定位：先确认 session_info 的 compose.fallbackTap。仅在两种定位都已确认指向同一业务动作时使用 tap + fallback，给出独立的 expect.visible；仅在 compose.fallbackTapAnyOf 可用时可改用 expect.anyOf，所有候选必须独立于两个点击目标。先等页面就绪，点击后超时不重试。旧版用 if.visible、then/else 各一个 tap，单结果接公共 wait，多结果接公共 waitAny（需该能力）。

寻找滚动目标：确认 compose.scrollUntil 后用 scrollUntil.visible 指定稳定标记，from/to 指定双元素端点，maxSwipes 必填（1–20）。timeoutMs 仅控制最终等待。此操作不能证明列表完整性。


长 ID 从采集到断言均保留原始字符串。超过 ±9007199254740991 的整数不能作精确判据；若数字已舍入，重新采集原文，不能转字符串补救。

### 可选的有限定位修复

仅在明确授权且可安全重复执行的测试流程中使用。确认 session_info 的 run.boundedAutoRepair 为 true 后，向 run 传入 `{"autoRepair":true,"replaySafe":true,"expect":{"visible":{"desc":"Finished"}}}`，将 Finished 替换为实际业务完成标志。最多执行三次、修复两次；不要混用 verificationId。发生超时或 review_required 时检查原画布和设备，不能直接重发。rolled_back 表示定位已恢复，不表示业务成功。旧客户端不支持时停止并提示升级。

当 session_info 声明 compose.scopedTarget 时，可在观察后使用 {"tap":{"withinId":"app:id/dialog","desc":"Close"}}。适用于单次 tap、double_tap、long_press、input.target 和 read。容器必须唯一，内部仅一个匹配后代，且能转成全屏唯一的稳定原生条件。withinId 只在编排时筛选，不是运行时父子关系约束。若业务必须依赖父子关系，请勿用此能力代替。

多状态等待：仅当 session_info 的 capabilities.compose.waitAny 为 true 时，使用 {"waitAny":[{"text":"第 2 页"},{"text":"加载失败"}],"timeoutMs":5000} 等待任一结果，再用 if.visible 分流。选择加载前不存在、加载后稳定可见的 2–8 个不同标记。重试须有明确失败信号、次数上限和成功守卫。旧端未声明时不要发送 waitAny，也不要把“或”改为串行等待。

### 回放中断后先查回执

已保存流程重新连接后，先确认流程和设备，使用原 verificationId 和原样的 expect、outputs（只传原本提供的字段）调用编辑器 info。查询不会重新执行。不要通过更换编号绕过未决记录。

- recoveryAction=inspect_device：可能已产生业务效果。先检查设备和业务记录，无法判定时交给用户，禁止自动重发。stop：停止本轮重试。
- repair_canvas：当前版本已经试过，先诊断并预览修改。review_changes：核对差异、剩余次数和设备起始状态，确认能安全重复执行后才回放。
- verified：仅当 currentVerified=true 且 matchesLast=true 才能引用上次通过结果。reassess_canvas：旧版本通过，当前版本未验证。
- initial_replay：此编号没有记录，不能据此断定设备从未执行过；先核对初始状态和授权。

旧版没有 recoveryAction 时检查 blocked、lastState、matchesLast 和 currentVerified。遇到 VERIFICATION_CONFLICT、CHECKPOINT_UNAVAILABLE、未保存草稿重开或证据矛盾，先核实原流程和设备，不继承通过状态。操作回执 handler_completed 只说明处理结束，不能替代业务断言。

任务恢复：info 携带 taskKind 时，若返回 next=inspect_canvas，先用 get 核对步骤和分支。lastCanvasEdit 仅代表同一流程和设备最近一次编辑，不能代替当前任务的验证回执。review_effects、reconcile_history、review_revision、review_limit 优先，按原编号核查。

恢复编辑阶段：info 同传原任务的 taskKind 和 authoringId。next=validate_canvas 表示当前画布与该任务已应用的编辑一致，直接调用 validate 核对结构，不重复提交编辑。next=inspect_canvas 时先读取画布，核对未决修改和人工变更。两种结果都不能证明已保存或业务成功。优化任务仍先核对基线；有未决执行时优先按返回的 next 核实原执行，不能直接重放。

同流程多任务：仅在 info 的 capabilities.authoringId 为 true 时，为每个编写任务生成独立的随机 UUID 作为 authoringId，info、compose、edit（含预览和提交）沿用同一值。该编号隔离编辑记录，不锁定画布，也不取代 verificationId、actionId 或 previewId。若 run 的输入 schema 明确支持 authoringId，独立回放时同时传入原 authoringId、独立的 verificationId 和业务断言。重启后用 info 同传这两个编号、taskKind 和原断言。VERIFICATION_CONFLICT 时停止并核对任务、设备及断言，不要换编号重试。旧记录按原参数查询，不能补认领；自动修复模式不传这两个编号。省略编号仅查询旧版共享记录。

任务编号丢失时先查询无参数 info 的 capabilities.recentAuthoringTasks。仅列出本机当前已保存流程和当前设备最近 8 个 UUID v4 编写任务中 24 小时内可读的记录。核对时间、画布及业务上下文再关联任务；多个候选不可只按顺序选择。列表缺失或为空不能证明从未写入。

恢复已绑定的回放：同一流程、设备和 authoringId 首次派发时绑定 verificationId。info 带 taskKind 和 authoringId 返回 requiresVerificationId=true 时，找回原 verificationId 与原业务断言，再查询 info。若无法找回，先核对执行历史；禁止以更换编号、删除任务参数或切换自动修复的方式重发。review_effects 表示结果未定，先核实原执行；review_delivery 仅进入交付检查。旧版未建立索引的任务仍须主动核对原记录。

若 capabilities.taskActionSummary 为 true，info 传原 taskKind 和 authoringId 可找回当前设备与流程下新记录的 taskActions 汇总。pending 非零或索引不可用时先核实现场，禁止重发。completed 仅表示处理器已返回。旧记录无索引，缺少汇总不证明未执行；仍需保留原 actionId。

交付复核：info 查询附 taskKind、原 authoringId、原 verificationId 和原断言。存在 delivery 时仅在 readyForReview=true 后进入人工交付复核。blockers 可能同时包含结构问题、缺少任务绑定、缺少断言、缺少当前回放和下一步操作；按 next 先处理未决事项。compare 仍须完成独立性能对照。requiresVerificationId=true 时先找回原验证编号和断言；structure=unchecked 表示尚未检查画布，不要据此修改脚本或重跑。缺失 delivery 时不可据此推断通过。复核资格不代表用户已确认保存或生产验收。

当 session_info 返回 compose.guidance=true 且业务条件已明确，可在编排请求中附上 guidance（见 references/flow-protocol.md）。说明会随模板共享，不写敏感信息；失败建议不会执行，必须另行编排实际分支和结果断言。

## 回放中断后先核实动作结果

动作派发后，在等待设备结果期间暂停，MCP 回放恢复时可能返回 `VERIFICATION_CONFLICT`。此时本轮验证没有通过，设备上的动作仍可能已经生效。脚本、设备或轮次变化也可能触发同一错误，不能单凭错误码判断是否执行过。

1. 停止自动重试。不要更换 `verificationId` 重跑，也不要把冲突当成定位失败去自动修复。
2. 若用户已接管，等用户交还控制权。核对流程、设备和脚本版本；有验证记录时先查询原记录，再重新观察目标页，不沿用旧元素引用。
3. 例如点击“提交”后暂停，恢复时先查结果记录。已生效则跳过重复提交，仍将原回放记为未通过；结果不明且重复执行会产生外部影响时，保留现场并请求人工核实。只有确认可安全重放后才能另开验证，独立记录新结果。

模块输出：确认 compose.library 和 compose.readOutput 后，可在定义中声明 inputs:["source","dest"]，steps:[{read:{id:{arg:"source"}},field:"text",as:{arg:"dest"},output:"parent"}]。每次调用通过 with:{source:"demo:id/title",dest:"firstTitle"} 传入定位和独立变量名。重复调用要换 dest；parent 只导出到直接上层，global 导出到全局。外层不会自动转发父级输出。参数在编排时替换，实际值由原生取值节点运行时读取。

当 session_info 的 run.decisionEvidence 为 node-status 时，带业务断言的 flow_run 可返回 decisionEvidence.rows。自动修复只保留最近一次执行的证据。每行 id 对应判断节点，status 为其状态，targets 按条件顺序列出目标节点状态，最后一项是 else。shared 表示共用目标（含 ifSkip），unknown 表示证据不足，exit 表示结束。truncated 时最多列出 32 个判断，每个只列前 15 个条件和 else。节点状态不能证明逐轮分支，不可替代业务断言。

可选提示弹窗：确认 compose.library 和 compose.waitAny 后，定义 {"id":"dismissOptional","version":2,"inputs":["dismissId","readyId"],"steps":[{"waitAny":[{"id":{"arg":"dismissId"}},{"id":{"arg":"readyId"}}],"timeoutMs":5000},{"if":{"visible":{"id":{"arg":"dismissId"}}},"then":[{"tap":{"id":{"arg":"dismissId"}}}]},{"wait":{"id":{"arg":"readyId"}},"timeoutMs":5000}]}，调用 {"use":"dismissOptional","version":2,"with":{"dismissId":"demo:id/dismiss_hint","readyId":"demo:id/list_ready"}}。示例 ID 要替换为实机已验证的唯一定位。仅用于明确无副作用的关闭提示；先等待关闭按钮或就绪标记出现，再判断、按需关闭并复核就绪。两个 ID 必须不同；readyId 必须仅在弹窗判定完成且页面可操作时出现。若页面会先显示就绪标记再弹窗，请改用更晚的可靠标记。若底层节点在遮挡期间仍存在，不能用它证明弹窗已关闭。未知弹窗、同意授权或提交操作不能套用。

嵌套 `module` 可在 `moduleConditions.visible` 能力可用时添加 `precondition`、`postcondition`，例如 `{"module":"Report","precondition":{"visible":{"id":"demo:id/ready"},"timeoutMs":4000},"steps":[{"tap":{"text":"Open"}}],"postcondition":{"visible":{"text":"Complete"},"timeoutMs":8000}}`。每个 visible 可组合固定 id/text/desc，同一控件须满足全部字段。若 moduleConditions.anyOf 可用，入口或出口可改用 `{"anyOf":[{"visible":{"id":"demo:id/results","text":"Ready"}},{"visible":{"desc":"Empty"}}],"timeoutMs":4500}`。每处在 visible 与 anyOf 中二选一，2–8 个不同候选共用一个原生 99 等待和超时；出口在分支汇合后执行。旧端在模块内部首尾显式写 wait。条件不能代替非空步骤或最终业务验收。

当 screen.rejectsExplicitlyDisabled 为 true，screen_act 对最近观察中唯一匹配且原始 enabled="false" 的点击、双击、长按或定向输入返回 TARGET_DISABLED（未派发、未录制）。检查页面前置条件，重新观察后再决定是否操作。状态缺失视为未知；可见性等待不代表按钮已启用，仍需验证业务结果。

当 session_info 声明 screen.uniqueActionPreflight 时，requireUnique:true 对 tap、double_tap、long_press 和定向 input 在派发前重新读取页面。TARGET_STALE 表示页面或上下文已变化，TARGET_UNVERIFIED 表示无法核验页面或实际定位条件。仅在 dispatched 和 recorded 均为 false 时，重新全屏观察、核对业务对象及容器，使用新 ref；仍不确定就停止，不要降级到坐标或取消唯一性校验。已派发或状态不明时先核实业务结果，禁止盲重试。旧版未声明该能力时不能假定已重新读取页面。

当 screen.verifiesInputFocus 为 true，requireUnique:true 的定向 input 会在点击后重新核对目标焦点。FOCUS_UNVERIFIED 表示聚焦点击已执行、文本未下发，不能当作整次未执行。先重新观察并检查字段、页面和草稿，禁止改用无目标输入绕过核验。

`compose.observedFieldCheck` 的 `phase` 为 `commit` 时，已观察页面上的 `input`、`read`、`readItem` 按对应能力在写入草稿前共用一次页面复核。先观察目标页再预览。遇到 `PREVIEW_CONFLICT` 时重新观察并核对应用、焦点和目标，再重新预览；不要直接重试提交。密码框交由用户处理。旧端缺少此能力时，涉及敏感字段的步骤留给人工。离线编排、后续页面和原生引擎运行期不受这次复核保护。

当 screen.verifiesRecordedInput 为 true，record:true 的 input 会重读页面。定向录制需先观察唯一目标，点击后核对焦点；无目标录制需当前有唯一启用的焦点。录制前和点击后都会核对可编辑性；未提供 editable 的自定义控件可能被拒绝，请人工检查。SENSITIVE_INPUT 表示检测到密码框，停止录制并由用户手动输入；检查 completedSteps 判断是否已点击。TARGET_UNVERIFIED 时先重新观察。禁止把真实秘密放入动作参数、变量默认值或脚本，未标记的敏感字段无法保证识别。

### 采集修复后返回起点

采集定位修复依赖当前协作会话中已验证的完整回放。关闭协作、切换目标或编辑器重载后基准失效。遇到 `collectionBlocked=NO_BASELINE` 时先检查失败步骤和当前草稿，保留未保存的修改。仅在可安全重放且有可信旧版本时，在同一设备、同一流程用相同的 `expect` 和 `outputs` 完整回放已知正确版本，确认业务及输出通过后再预览并重新应用待测改动。没有可信版本时，重新观察页面并局部修正定位，再独立验证。禁止用失败脚本反复重试来建立基准。

仅在已验证且允许按返回键的测试路径上，采集修复可显式附加 `returnViaBack: [{"visible":{"text":"Settings"}}]`。需同时提供 `autoRepair:true`、`replaySafe:true`、`expect` 和非空 `outputs`。每项描述按一次 Android 返回键后应出现的页面，按顺序填写 1–4 项，标记须互斥，最后一项必须对应原始起点。仅对完整流程使用。旧版编辑器未声明支持时停止，不要移除参数后自动重发。

当 session_info 声明 compose.guardedRead，且读取的字段可能没有写入时，可用 if.read（见 flow-protocol）。必须给出非空 then 和 else，只在 then 消费本轮读值。else 应明确报告缺写或安全退出。先在设备上分别核验两条路径的实际输出。引擎完成或命中分支不能代替输出断言；OUTPUT_UNAVAILABLE 时保留未知结果，先检查写入证据，禁止据此重放有副作用的动作。
