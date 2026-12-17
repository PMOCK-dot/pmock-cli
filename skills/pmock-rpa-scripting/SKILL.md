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

切换设备、流程或重新开启协作后重新查询会话。遇到 `STALE_REF` 重新观察；超时、录制失败（`RECORD_FAILED`）或后续观察失败（`OBSERVE_FAILED`）时，动作可能已在手机执行，先核对屏幕和流程，避免重放。

只通过 MCP 阅读时，向 `pmock_docs` 传 `{"command":"pmock-rpa-scripting flow-protocol"}` 打开协议，替换末尾主题为 `node-selection` 或 `modular-patterns` 可查另外两页。

首次连接时用 `describe:true` 核对所需参数，同一会话复用结果。旧版桌面端若不支持下述扩展，改用默认 get、文本 validate 和 act 返回的新屏幕，手动确认唯一性与预期状态；不要为补做检查而重放动作。

## 硬约束

- **禁止等待时间。** 不用 `type:99` 且不带 `condBox` 的固定等待；所有状态等待都用“等待元素”节点。没有可观察目标时，先调整流程或选择下一稳定状态元素，不能退回固定延时。
- **禁止固定坐标。** 点击、双击、长按、滑动、拖动只用元素条件定位（`posType:1` + `condBox`）；禁止 `posType:2` 固定坐标和 `posType:3` 随机范围坐标。`screen act` 必须使用最新 `ref` 或元素 `target`，滑动还要配合方向。
- **模块必须是独立容器。** 每个命名模块都由 `wrap_loop` 创建成独立 `type:1000` 循环容器，并嵌套在 `[主流程]` 或父模块容器内；不能用步骤名前缀代替容器。
- **结构节点用专用操作。** IF 用 `add_if`（`type:101`），循环用 `wrap_loop`（`type:1000`）；不要用裸 `add_step` 手工拼条件或循环内部结构。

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
