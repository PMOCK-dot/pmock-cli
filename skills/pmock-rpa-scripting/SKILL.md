---
name: pmock-rpa-scripting
description: "Use when writing, editing, validating or debugging PMOCK RPA scripts in the desktop editor via pmock-cli MCP. Verify UI steps on the device before writing them. 编写、修改、校验或调试 PMOCK 云手机 RPA 流程脚本时使用，逐页核实后再写入。"
metadata:
  short-description: "PMOCK RPA 节点选型与流程编写"
---

# PMOCK RPA 流程脚本

目标是通过 `pmock-cli mcp` 产出可由 PMOCK 编辑器保存和运行的确定性流程模板。AI 只负责编写与验证，不参与定时运行。

## 先确定任务边界

在 PMOCK 桌面端打开目标流程，开启「更多 → AI 协作 → 允许 AI 操作」。这只建立连接，不代表用户同意操作手机、运行或保存。管理云端模板、下发定时任务时改用 `pmock-rpa` Skill。

依次用 `editor sessions` → `editor info` → `editor get` 核对目标会话、流程、设备和原图。选定后每次调用都传同一个 `sessionId`。没有会话时请用户开启协作；多个会话无法区分时先问，不默认选第一个。切换流程、设备或重连后重新核对。

- **新建**：确认是空白或用户指定的新流程，遇到已有内容先澄清。`editor edit` 直接修改当前流程，保存是单独的操作。
- **局部修改**：按 [局部修改](references/flow-protocol.md#局部修改) 保留其他路径。只改变量声明、已有输入值等不涉及页面定位或交互路径的内容时，核对原图后可直接改目标字段。
- **只读排查**：只读原图、已有报错和必要的页面状态，可用 `editor validate` 检查结构。指出失败步骤、证据和仍缺的信息，不编辑、操作手机、试跑或保存。

## 逐页核实后写入

**新增或改变页面交互时，先在目标手机上走通这一步，再写入当前流程。** 用户描述、旧流程、示例和截图只能提供线索，不能据此填写未到达页面的选择器、等待条件或分支。

1. **观察当前页**：用 `screen observe` 读取最新 UI 树，核对页面和目标元素。点击、输入聚焦等必须能唯一定位。等待、读取和 IF 的页面条件必须来自实际观察。
2. **执行并确认**：在用户授权范围内用 `screen act` 单步操作，未授权录制时显式传 `record:false`（仍会操作手机）。操作后重新 `screen observe`，核对页面、焦点或业务结果是否符合预期。动作返回成功不等于目标已达成。
3. **写入已核实的步骤**：用 `editor edit` 写入，进入下一页后重复上述过程。仅在用户授权录制时用 `record` 随动作写入，随后同样核实结果，不重复添加。
4. **回读和校验**：每批写入（含录制）后用 `editor get` 比对改动、保留路径和定位条件，再用 `editor validate` 检查结构。

未获操作授权、目标不唯一、页面无法进入或结果不符时，停在该步，说明缺什么。可请用户手动操作并观察前后状态。未走过的分支不补写，已有分支保持原样。

例如，搜索后打开一条结果：先核实搜索框、输入和提交动作。只有进入结果页并观察到列表，才能确定等待元素和列表项定位；只有点开并确认详情页后，才写入打开详情的动作。

## 连接与调用

下文用「组名 + 动作」简写调用。`editor edit` 表示调用 `pmock_rpa_editor`，顶层 `action` 为 `edit`；`screen observe` 表示调用 `pmock_rpa_screen`，顶层 `action` 为 `observe`。参数直接放在 `params`，不再套一层 `json`。用顶层 `describe:true` 查询当前动作参数，不猜测扩展字段。

| MCP 工具 | 顶层 action | 示例输入 |
| --- | --- | --- |
| `pmock_rpa_editor` | sessions、info、get、edit、validate、run、save | `{"action":"sessions"}` |
| `pmock_rpa_editor` | 查看 edit 的参数，不执行 | `{"action":"edit","describe":true}` |
| `pmock_rpa_screen` | observe、act | `{"action":"observe","params":{"sessionId":"e7"}}` |

将 `e7` 换成实际会话。编辑操作放入 `params.ops` 数组。终端示例：`pmock-cli rpa editor edit --describe`、`pmock-cli rpa screen observe --session-id e7`。

只通过 MCP 阅读时，向 `pmock_docs` 传 `{"command":"pmock-rpa-scripting flow-protocol"}` 打开协议，将末尾主题换成 `node-selection` 可查节点适用场景。

## 节点选择规则

- 按 [节点适用场景](references/node-selection.md) 选择负责当前状态转换的节点。点击不等于输入，滑动不等于拖动，关闭 APP 不等于返回。普通节点用 `add_step`，`step.type` 是数字动作码；IF 用 `add_if`（`101`），只有需要重复执行时才用 `wrap_loop`（`1000`）。单次执行的步骤直接连接，不用循环分组。
- 只用等待元素（`type:99` + 有效 `condBox`）。没有可观察条件时，指出缺少的元素，不用固定延时。点击、双击、长按只用元素定位（`posType:1` + `condBox`）；不使用固定、比例或随机坐标。`screen act` 传显式元素条件，不传可能回退到坐标的 `ref`。
- 当前 `screen act swipe` 会生成坐标，禁止执行或录制。滑动、拖动必须能用元素唯一定位起止两端，先请用户手动演示并观察前后状态，确认协议支持后才用 `add_step` 写入。
- 输入值优先复用已有变量 `${name}`，缺少时用 `set_params` 声明。只改用户指定的参数，不覆盖同名参数的原有定义。

## 校验、试跑与交付

- 按 [流程协议](references/flow-protocol.md) 核对入口、成功和失败连线、IF 各出口、循环边界和变量。循环要有推进条件和次数上限。既有问题单列说明，不顺带重构。
- 仅在用户授权整图试跑时调用 `editor run`。先校验并检查所有可达路径；发布、支付、删除、安装/卸载、ADB、网络请求等须确认目标和副作用。只授权一段而下游可能越界时，原图不跑，不临时断线；仅在另行授权的安全副本上重新核对、校验后试跑。
- 超时、录制或观察失败、用户接管时先核实屏幕、业务结果和当前流程，不重放动作，详见 [中断恢复](references/flow-protocol.md#中断恢复)。
- 仅在用户要求保存时单独调用 `editor save`，以编辑器确认结果为准；拒绝后不重试。
- 分别报告 **逐步观察和操作结果、实际写入内容、结构校验、整图试跑、未覆盖路径、保存结果**。只做过单步操作就写明“未运行整图”；不能用结构校验或某一条路径的结果代替其他路径的验证。
