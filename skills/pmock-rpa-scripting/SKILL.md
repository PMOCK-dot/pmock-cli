---
name: pmock-rpa-scripting
description: "Use when writing, editing, validating or debugging PMOCK RPA scripts in the desktop editor via pmock-cli MCP. Covers element selectors, conditional branches, nested loops, recording and device verification. 编写、修改、校验或调试 PMOCK 云手机 RPA 流程脚本时使用。"
metadata:
  short-description: "PMOCK RPA 节点选型与嵌套容器模块化"
---

# PMOCK RPA 流程脚本

目标是通过 `pmock-cli mcp` 产出可由 PMOCK 编辑器保存和运行的确定性流程模板。AI 只负责编写与验证，不参与定时运行。

## 先确定任务边界

在 PMOCK 桌面端打开目标流程，开启「更多 → AI 协作 → 允许 AI 操作」。这只建立连接，不代表用户同意操作手机、运行或保存。管理云端模板、下发定时任务时改用 `pmock-rpa` Skill。

1. 依次用 `editor sessions` → `editor info` → `editor get` 核对目标会话、流程、设备和原图。选定后每次调用都传同一个 `sessionId`。没有会话时请用户开启协作；多个会话无法区分时先问，不默认选第一个。切换流程、设备或重连后重新核对。
2. 按用户要求选择下表中的操作。只说“写一个”“改一下”“先看看”就停在草稿；“验证”默认指结构校验。仅在需要核实页面时用 `screen observe` 只读观察。

| 用户要做什么 | 操作和停止点 |
| --- | --- |
| 新建草稿 | 确认是空白或指定的新流程，遇到已有内容先澄清，不覆盖或追加。简单任务只加必要节点；复杂任务先设计模块树，再用 `editor edit` 写入。 |
| 局部修改 | 先读 [模块模式](references/modular-patterns.md) 核对原路径，优先原位改目标字段，保留其余参数、分支和作用域。不为分组重包旧图。 |
| 只读排查 | 只读原图、已有报错和必要的页面状态，可用 `editor validate` 检查结构。指出失败步骤、证据和仍缺的信息；不编辑、操作手机、试跑或保存。 |
| 授权试跑或录制 | 核实设备、数据、实际执行范围和副作用。只执行用户明确授权的动作；单步操作、写入录制、整图运行和保存分别判断。 |

**每批草稿都走 `editor edit` → `editor get` → `editor validate`。** 回读比较实际改动、保留路径和定位条件，再检查校验结果。草稿阶段不调用 `screen act` 或 `editor run`；即使 `record:false` 也会实际操作手机。仅在用户要求保存时单独调用 `editor save`，以编辑器确认结果为准；拒绝后不重试。

## 连接与调用

下文用「组名 + 动作」简写调用。`editor edit` 表示调用 `pmock_rpa_editor`，顶层 `action` 为 `edit`；`screen observe` 表示调用 `pmock_rpa_screen`，顶层 `action` 为 `observe`。参数直接放在 `params`，不再套一层 `json`。用顶层 `describe:true` 查询当前动作参数，不猜测扩展字段。

| MCP 工具 | 顶层 action | 示例输入 |
| --- | --- | --- |
| `pmock_rpa_editor` | sessions、info、get、edit、validate、run、save | `{"action":"sessions"}` |
| `pmock_rpa_editor` | 查看 edit 的参数，不执行 | `{"action":"edit","describe":true}` |
| `pmock_rpa_screen` | observe、act | `{"action":"observe","params":{"sessionId":"e7"}}` |

将 `e7` 换成实际会话。编辑操作放入 `params.ops` 数组。终端示例：`pmock-cli rpa editor edit --describe`、`pmock-cli rpa screen observe --session-id e7`。

只通过 MCP 阅读时，向 `pmock_docs` 传 `{"command":"pmock-rpa-scripting flow-protocol"}` 打开协议，替换末尾主题为 `node-selection` 或 `modular-patterns` 可查另外两页。

## 节点选择规则

- 按 [节点适用场景](references/node-selection.md) 选择负责当前状态转换的节点。点击不等于输入，滑动不等于拖动，关闭 APP 不等于返回。普通节点用 `add_step`，`step.type` 是数字动作码；IF 用 `add_if`（`101`），循环用 `wrap_loop`（`1000`）。
- 只用等待元素（`type:99` + 有效 `condBox`）。没有可观察条件时，指出缺少的元素，不用固定延时。点击、双击、长按只用元素定位（`posType:1` + `condBox`）；不使用固定、比例或随机坐标。
- 滑动、拖动只在协议支持且起止两端都能唯一定位元素时用 `editor edit` 的 `add_step` 写草稿。当前 `screen act swipe` 即使给了列表和方向也会生成坐标，禁止执行或录制。
- 输入值优先复用已有变量 `${name}`，缺少时用 `set_params` 声明。只改用户指定的参数，不覆盖同名参数的原有定义。

## 新建复杂流程的模块化规则

先列出 `[主流程] → 模块 → 子模块` 的容器树及每个模块的进入状态、退出条件和失败策略。先加同层普通步骤，再从内向外包装线性片段，最后在容器内补 IF 和分支。具体顺序和旧图保护见 [模块模式](references/modular-patterns.md)。

- **每个模块必须有独立容器。** 模块的步骤只能放在自己的 `type:1000` 容器 `actions` 内，不能和其他模块混在同一容器里。单次模块也用容器，参数为 `boxType:1`、`timesRange:["1","1"]`。
- **全部模块嵌套在 `[主流程]`。** 各顶层模块嵌套在 `[主流程]` 父容器内；需要子模块时，在父模块容器内继续嵌套。不能把所有模块平铺成顶层长链。
- **容器名就是模块名。** 容器名使用稳定前缀，如 `[入口]`、`[守卫]`、`[导航]`、`[主循环]`、`[单条处理]`、`[收尾]`。步骤名保持同一模块内一致，但名称不能代替容器。
- **一个模块只负责一个可验证的状态转换。** 例如“启动并进入首页”“清理可选弹窗”“搜索并进入结果页”“逐条处理列表”“返回桌面”。不要让一个模块同时做导航、业务操作和异常恢复。
- **不能跨容器连线。** 分支和循环只能指向同一作用域内的步骤；模块之间由父容器内的连线衔接，不依赖跨层跳转。
- **重复动作必须收进真实循环。** 同一段序列出现两次以上时，用 `wrap_loop` 建立单一循环体；单条处理应只包含“一条数据”的动作和推进逻辑，并嵌套在主循环容器内。
- **守卫集中在模块边界。** 可选弹窗、广告、登录状态、权限提示、空列表等，应在独立守卫模块内统一处理，不要散落在各业务步骤之间。
- **当前 MCP 没有可调用的子流程/include 节点。** 不要臆造 PMOCK 不支持的步骤类型；模块复用通过容器契约、变量和模板文档实现。

## 校验、试跑与交付

- 按 [流程协议](references/flow-protocol.md) 核对入口、成功和失败连线、IF 各出口、循环边界和变量。真实循环要有推进条件和次数上限。既有问题单列说明，不顺带重构。
- 仅在授权单步操作时用 `screen act`。操作前用最新 `screen observe` 确认目标唯一，传显式元素条件，不传可能回退到坐标的 `ref`。每次动作后重新观察。重名、过期或无法确认时停止操作，先补证据。
- `editor run` 执行整图。先校验并检查所有可达路径；发布、支付、删除、安装/卸载、ADB、网络请求等须确认目标和副作用。只授权一段而下游可能越界时，原图不跑，不临时断线；仅在另行授权的安全副本上重新核对、校验后试跑。
- 超时、录制或观察失败、用户接管时停止重放，先核实屏幕、业务结果和草稿。已生效只补缺失的草稿；结果未知就暂停，详见 [中断恢复](references/flow-protocol.md#中断恢复)。
- 分别报告 **已写入、校验结果、实跑路径、未覆盖路径、保存状态**。未运行写明“未真机验证”；校验通过不代表真机成功，命中一个分支不代表其他分支也成功。
