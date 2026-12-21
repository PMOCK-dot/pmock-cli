# PMOCK RPA MCP 流程协议速查

以当前 `pmock-cli mcp` 的实际返回为准；本文件用于避免常见的结构性错误。


未发现桌面运行时或关闭客户端连接时，`describe:true` / `--describe` 返回 `schemaSource:"cli_snapshot", runtimeVerified:false`，仅供离线规划。连接后重新查询，以当前桌面端和会话能力为准。

指定 `after`、`branch` 或 `inlineMain` 时，CLI 会在发送步骤前核对在线桌面协议，和预览共用一次查询。IF 条件分支从 `1` 开始，其他情况使用 `else`，不能使用 `0`。分支名和数字索引按实际类型匹配。若返回 `EDITOR_CAPABILITY_MISMATCH`，请核对桌面版本和目标位置，不能删除定位参数后改为默认追加。

## 节点动作码

`add_step` 的 `step.type` 是协议动作码（数字），不是编辑器里的 `NodeType` 字符串。每个节点的适用场景、区分方式和关键字段见 [node-selection.md](node-selection.md)。

特别注意：

- 点击 `1`、双击 `2`、滑动 `3`、拖动 `4`、输入 `5`、长按 `6`、APP 操作 `7`、按键 `10`。
- 点击、双击、长按、滑动、拖动必须元素定位：`posType:1` + `condBox`；禁止 `posType:2` 固定坐标和 `posType:3` 随机范围坐标。
- 等待只使用 `type:99` + `condBox`（等待元素）；`type:99` 不带 `condBox` 是等待时间，禁止生成。
- IF 使用 `101`，循环和模块容器使用 `1000`，退出循环和开始/结束使用 `0`。
- IF 和循环分别用 `add_if`、`wrap_loop` 创建，不要手工拼内部结构。

## 工具角色

| 简写（editor = `pmock_rpa_editor`，screen = `pmock_rpa_screen`） | 用途 |
| --- | --- |
| `editor sessions` | 列出开启了“AI 协作”的编辑器会话 |
| `editor info` | 查看流程名、手机和屏幕尺寸 |
| `screen observe` | 读取当前 UI 树；树为空时可加 `image: true` |
| `screen act` | 在真机执行一个动作；可用 `record` 加入流程 |
| `editor get` | 读取当前流程的紧凑协议视图 |
| `editor edit` | 批量新增/修改/连线/设置变量/包循环 |
| `editor validate` | 检查结构、分支、作用域、变量和协议问题 |
| `editor run` | 在真机运行整条流程并返回每步状态 |
| `editor save` | 请求用户确认保存模板；用户可能拒绝 |

## 流程结构

```json
{
  "headerIdx": 1,
  "params": [],
  "steps": [{"idx":1,"id":"open","type":7,"name":"打开示例应用","opType":"1","pkg":"com.example.app","ifOk":0,"ifFail":0,"ifSkip":0}]
}
```

- `headerIdx`：顶层入口步骤的 `idx`，不能指向循环体内。
- `idx`：全流程唯一正整数；`0` 表示结束。
- `id`：稳定步骤标识；`editor edit` 用它定位步骤。
- `ifOk` / `ifFail` / `ifSkip`：指向同作用域内步骤的 `idx`，不是 `id`。
- 普通步骤成功后走 `ifOk`，失败走 `ifFail`。
- 顶层步骤顺序不等于执行顺序，以 `ifOk` / `ifFail` 连线为准。

## 动作类型

| 类型 | 动作 |
| --- | --- |
| `1` | 点击 |
| `2` | 双击 |
| `3` | 滑动 |
| `4` | 拖动 |
| `5` | 输入 |
| `6` | 长按 |
| `7` | App 启停 |
| `10` | 按键 |
| `99` | 等待元素（必须带 `condBox`） |
| `101` | IF 条件 |
| `1000` | 循环体 / 模块容器 |

不要使用 `type: 100`；编辑器无法加载它。不要手工生成循环体，使用 `wrap_loop`。

## editor edit 操作

调用 `pmock_rpa_editor`，将下方每个操作对象放在 `params.ops` 数组中。例如，在确认目标流程和页面元素后添加一个等待元素步骤：

```json
{"action":"edit","params":{"sessionId":"e7","ops":[{"op":"add_step","step":{"type":99,"name":"等待搜索框","condBox":{"condList":[[{"field":"resource-id","op":"EQ","value":"com.app:id/search"}]]}}}]}}
```

将会话和元素 ID 换成实际值。下列片段只表示单个操作。

所有操作按数组顺序执行，整批只产生一条撤销记录。新增步骤可用 `after: "$prev"` 引用同批上一个新增步骤。

### add_step

```json
{
  "op":"add_step",
  "after":"existing_id",
  "branch":"ok",
  "step":{
    "type":1,
    "name":"[导航] 点击搜索",
    "posType":1,
    "condBox":{
      "condList":[[{"field":"resource-id","op":"EQ","value":"com.app:id/search"}]]
    }
  }
}
```

- `after` 省略时接在当前主线链尾。
- `after` 是 IF 时必须指定 `branch`：case 序号或 `"else"`。
- 普通步骤用 `"ok"` / `"fail"`。
- 点击、双击、长按、滑动、拖动的手工步骤必须带 `posType:1` 和元素 `condBox`；不能只写 `type` 和 `name`。
- 等待元素必须带 `condBox`；仅写 `type:99` 会变成固定等待，禁止。
- 能用 `screen act` 的 `params.record` 录出的动作，优先录制，不要手写所有字段。

### add_if

```json
{
  "op":"add_if",
  "id":"guard_popup",
  "name":"[守卫] 可选弹窗",
  "cases":[
    {"element":{"text":"Not now"}},
    {"element":{"selector":[{"field":"content-desc","op":"LIKE","value":"Close"}]}}
  ],
  "else":null
}
```

- `cases` 必须非空。
- 每个 case 只能给 `condBox` 或 `variable` 之一（工具也接受 `element` 简写）。
- 不填 `to`：命中后继续到 IF 后面的主线。
- `to: null`：命中后结束。
- `else` 不填：不命中时继续到 IF 后面的主线；`null` 表示结束。
- `to` / `else` 指向的目标必须与 IF 在同一层。

给 IF 的分支加步骤（点击仍必须元素定位）：

```json
{
  "op":"add_step",
  "after":"guard_popup",
  "branch":1,
  "step":{
    "type":1,
    "name":"[守卫] 关闭弹窗",
    "posType":1,
    "condBox":{
      "condList":[[{"field":"resource-id","op":"EQ","value":"com.app:id/close"}]]
    }
  }
}
```

### update_step / remove_step / connect

- `update_step`：`{op:"update_step", id:"...", patch:{...}}`，按字段合并。
- `remove_step`：删除后，原本进入它的步骤会改走它的后继（IF 走 else）。
- `connect`：`{op:"connect", from:"...", on:"ok"|"fail"|case序号|"else", to:"step_id"|null}`，只允许同作用域目标。

### set_params / remove_params

```json
{"op":"set_params","params":[{"name":"keyword","type":"string","required":true,"defaultValue":"","description":"搜索关键词"}]}
```

- 参数名使用字母、数字、下划线，且不能以数字开头。
- 流程中用 `${name}` 引用变量；参数声明处不要写 `${}`。
- 循环的 `envParam` / `idxParam` 是循环局部变量，不需要在顶层重复声明。
- 不要使用未声明的变量；`editor validate` 会报错。

### wrap_loop

`wrap_loop` 既创建真实重复循环，也创建模块容器。**每个命名模块都必须是独立 `type:1000` 容器**，并嵌套在 `[主流程]` 或父模块容器内。

单次模块：

```json
{
  "op":"wrap_loop",
  "ids":["step_a","step_b"],
  "boxType":1,
  "timesRange":["1","1"],
  "name":"[入口] 启动并进入首页"
}
```

真实重复模块：

```json
{
  "op":"wrap_loop",
  "ids":["step_open","step_act","step_back"],
  "boxType":1,
  "name":"[主循环] 处理条数",
  "timesRange":["10","10"],
  "idxParam":"i"
}
```

- `ids` 必须是同一层、按执行顺序连续排列的步骤或容器；不能跨层选择，也不能只选一部分。
- `boxType`：
  - `1`：次数循环；单次模块和固定次数业务循环都用它
  - `2`：元素循环，使用 `condBox`
  - `3`：数据循环，使用 `content`
  - `4`：条件循环，使用 `condBox`
- `boxType` 2/3/4 需要 `envParam` 接收当前元素/行；`idxParam` 可选。
- `boxType: 3` 的 `content` 用逐行文本或 JSON 字符串数组。
- 嵌套顺序：先把模块内步骤包成模块容器，再把同层模块容器一起包进 `[主流程]` 或父模块容器；子模块先加到父模块 `actions` 作用域内，再在该作用域执行 `wrap_loop`。
- 修改已有模块时，`after` 要指向模块容器内部的步骤，才能把新步骤留在同一容器；指向模块容器本身会插到父容器。
- 不能把 IF 包进新循环体；先把普通步骤包成容器，再在容器内 `add_if`。若模块以条件判断为主，先放一个可观察的普通步骤（例如等待元素）作为锚点。
- 循环体内不能跳到循环外；模块之间不能跨容器连线；循环结束后的 `ifOk` 由工具自动接到原后继。

## 条件格式

元素条件：

```json
{"condList":[[{"field":"resource-id","op":"EQ","value":"com.app:id/search"}]]}
```

- 外层列表是 OR，内层列表是 AND。
- 常见字段：`text`、`content-desc`、`resource-id`、`class`、`package`。
- 常见操作：`EQ`、`LIKE`、`LIKE_LEFT`、`LIKE_RIGHT`。
- 精确文本 `EQ` 容易因语言或版本变化失效；优先 `LIKE` 或准备多个候选 case。
- 避免 `index` 定位；节点顺序变化时流程会漂移。

变量条件示例：

```json
{"variable":{"name":"count","op":">","value":0}}
```

可用操作：`=`、`!=`、`>`、`>=`、`<`、`<=`、`contains`、`not_contains`、`empty`、`not_empty`。变量名可带或不带 `${}`。

## 校验规则

### 硬约束自查

`editor validate` 不一定能识别以下写法，必须结合 `editor get` 自查：

- 是否存在 `type:99` 且没有 `condBox` 的等待时间节点。
- 是否存在 `posType:2` 或 `posType:3` 的点击、双击、长按、滑动、拖动。
- 是否存在固定 `{x,y}`、固定 `from/to` 或屏幕比例换算坐标。
- 每个命名模块是否都有独立 `type:1000` 容器，而不是只靠步骤名前缀分段。
- 单次模块是否使用 `boxType:1`、`timesRange:["1","1"]`。
- 模块容器是否嵌套在 `[主流程]` 或明确的父模块容器内，模块之间是否有跨容器连线。
- 模块内部步骤是否都在自己的 `actions` 作用域中，子模块是否正确嵌套在父模块内。

### `editor validate` 检查项

`editor validate` 会重点检查：

- `idx` 是否全流程唯一且有效。
- 所有 `ifOk` / `ifFail` / IF case 目标是否存在。
- 是否跨作用域跳转。
- 顶层 `headerIdx` 是否存在且指向顶层步骤。
- 每个循环体是否有 `actions`、`headerIdx` 和正确的作用域。
- 是否存在不可达步骤或提前结束的死路。
- IF case 是否只有元素条件或变量条件，且结构可加载。
- 是否使用 `type: 100`、`maxTimes`、`query`、`query2` 等废弃字段。
- `${variable}` 是否已声明，或是否由读取步骤/循环局部变量产生。
- 是否有精确文本、按 index 定位等脆弱选择器警告。

错误必须先修；警告要判断是否会导致真实运行不稳定。不要忽略“所有分支都指向同一处”或“某步骤没有出口”的警告。

## screen act 的录制参数（params.record）

- `record: true`：把动作接到当前主线链尾；尾部 IF 的开放分支会一起汇合到新步骤。
- `record: {after, branch}`：把动作放到指定步骤的分支。`branch` 对普通步骤是 `ok`/`fail`，对 IF 是 case 序号或 `"else"`。
- 点击、双击、长按必须带元素 `target`；滑动必须带滑动区域 `target` 和 `direction`；等待必须带等待元素 `target`。不要录制 `{x,y}`、固定 `from/to` 或无目标等待。
- 只有成功执行的动作才会录制；动作仍可能已在手机上发生但录制失败，需重新观察并修正。
- 输入 `${name}` 时，工具会把它按变量默认值输入，并录制为变量引用；不要用变量替代用户没有提供的敏感值。

## 真机运行

`editor run` 会先校验，再在真机执行完整流程。失败时会返回失败时的屏幕；据此定位到具体模块，修复后重跑。不要只看 `editor validate` 通过就声称流程可用。

`editor save` 会打开用户确认流程；用户拒绝时只报告结果，不要重复调用。

### compose 动作后置条件与旧版兼容

支持动作后置条件的桌面端可在 `editor compose` 的普通动作上写 `expect: {visible: {id: "app:id/results"}}`，编译为紧跟该动作的原生等待元素节点。先用 `params.dryRun:true` 核对预览；旧版报 `unknown field expect` 时改为显式 `wait`。`screen act` 的 `expect` 仍只校验实机，录制时不会自动补等待。

示例（以下是 params，元素 ID 仅为示意）：

```json
{"module":"搜索结果","dryRun":true,"steps":[{"tap":{"id":"app:id/search"},"expect":{"visible":{"id":"app:id/results"}},"timeoutMs":8000}]}
```

兼容写法（同样的原生步骤）：

```json
{"module":"搜索结果","dryRun":true,"steps":[{"tap":{"id":"app:id/search"}},{"wait":{"id":"app:id/results"},"timeoutMs":8000}]}
```

- 适用于 app、tap、double_tap、long_press、input、key；在 if 分支内只等待该分支的结果，在循环体内每轮等待。timeoutMs 属于等待，取 1–60000 的整数。
- visible 只接受 id、text、desc 之一，值为非空字符串。引用 ref 在页面变化后会过期。禁止将 gone、allOf、anyOf 静默改成等待其中一项；需要保留完整业务条件，不能表达时报告限制。
- 预览不会执行手机操作。确认节点和跳转后仅提交一次。请求超时先回读模块，避免重复写入。

### 编辑器会话能力协商

读取当前会话 info 最后一行的 `capabilities: ` JSON（version=1）；切换会话后重新读取。只在 `compose.expect.visible` 列出目标字段时使用动作内联 expect，且只选一个字段。缺失声明、版本未知或字段不支持时，使用显式 wait 并先 dryRun；若 compose 本身不可用，改用已支持的 edit 操作。仅当 compose.expect.anyOf.visibleOnly 为 true，普通动作才可使用 {"tap":{"text":"下一页"},"expect":{"anyOf":[{"visible":{"text":"第 2 页"}},{"visible":{"text":"加载失败"}}]},"timeoutMs":5000}。只允许 2–8 个不同的 visible 分支；旧端如支持 waitAny 则改用显式 waitAny。等待结束后按状态分流，不能据此断言业务成功。备用点击默认要求单一 expect.visible；只有同时支持 compose.fallbackTap 和 compose.fallbackTapAnyOf 时，才可使用 expect.anyOf。多结果在旧端须用 if.visible 分流点击后接公共 waitAny；若不支持 waitAny，停止并说明限制。禁止内联 gone、allOf、嵌套组合和临时 ref。`screen.selectorQuality` 是静态风险提示，唯一性另看当前快照的 unique。

仅当 info 的 screen.recordExpectation 包含 visible 时，才可向 screen_act 同时传 `record:true, recordExpectation:true, expect:{visible:{desc:"Close"}}, timeoutMs:5000`。默认每个 visible 仅用一个字面量 id/text/desc。若 screen.recordCompoundVisible 为 true，可组合字段，如 `visible:{id:"demo:id/close",desc:"Close"}`，所有字段必须在同一控件上匹配。仅当 screen.recordExpectation 同时声明 anyOf 时，可录制 `expect:{anyOf:[{visible:{id:"demo:id/results"}},{visible:{text:"No results"}}]}`。每项沿用上述 visible 规则，限 2–8 个不同条件。录制保留全部候选，共用一个原生等待和超时。gone、allOf 与嵌套条件仅用于探索。满足后一起录入动作和原生等待，默认仍只录动作。EXPECT_TIMEOUT 或 RECORD_CONFLICT 时检查 dispatched 和画布，禁止盲目重发已执行的动作。

若 info 的 compose.compactPreview 为 true，已知编排内容且无需检查原生树时，预览与提交均传 compactPreview:true，省去 preview 子树。仍须检查 valid、issues、动作范围及节点增量。诊断仍可能含业务数据。需要逐节点审阅时省略该字段重新预览，使用新凭据。

当 info 的 compose.previewId 为 true，先 dryRun:true，确认 valid 后以相同参数及返回的 previewId、dryRun:false 提交。仅最近一次有效预览可用。网络重试沿用同一 previewId，不能移除保护重发。PREVIEW_EXPIRED 或 PREVIEW_CONFLICT 时先读回画布核对是否已写入，再决定是否需要重新预览。

局部修改：仅当当前会话 info 的 edit.dryRun、edit.previewId 均为 true 时，使用 edit({ops,dryRun:true})，核对 changes、issues 和 valid 后提交 edit({ops,previewId})。旧编辑器可能忽略 dryRun 直接写入，不要用写操作试探能力。edit 与 compose 共享最近一次有效预览，凭据不能跨操作类型使用；冲突时先读回，禁止去掉凭据直接重发。

自动修复汇总回执：`dispatchCount` 只统计已确认派发的回放，不含预检、读屏和修复操作。若后续预检被拦截，`blockedBeforeReplay` 是拦截原因，`engine`、`executed`、`failedStepIds` 描述上次执行。例如 `dispatchCount:1, blockedBeforeReplay:"MARKER_ALREADY_VISIBLE"` 表示已经执行一次，第二次未执行。此时 `dispatched:true`，业务结果待复核，不能重发。首次预检直接拒绝时以 `dispatched:false` 和原错误码为准；字段缺失不能推断未执行。

当 info 的 `run.expect` 包含 `appeared`，可在独立回放中使用顶层 `expect:{appeared:{text:"订单 A123 已完成"}}`。该标志须在派发前不存在、末屏出现，不能嵌入 allOf 或 anyOf。它只证明状态变化，仍需关联本轮输入。`MARKER_ALREADY_VISIBLE` 或 `EVIDENCE_UNAVAILABLE` 且 `dispatched:false` 时，先核实起始页和读屏证据，勿自动重试或降级成 visible。

若 `run.appearedFrom:true`，可用 `expect:{from:{visible:{text:"测试订单 A123"}},appeared:{text:"订单 A123 已完成"}}`。from 仅与顶层 appeared 搭配，每个候选必须包含正向可见条件。两项预检共用一次读屏；`START_STATE_MISMATCH` 表示起始页不符，未派发本次执行。先核实测试数据并安全恢复起始页，恢复查询保留原断言。旧端不支持时不要静默删掉必要的起始条件。

独立回放：info.run.expect 支持时，在 run 传 `expect:{allOf:[{visible:{id:"app:id/results"}},{gone:{text:"Error"}}]}`。先在原生脚本内等待业务结束，再核验一次末屏。若任务要求本次操作产生新结果，不能只检查操作前已存在的通用控件（如关闭按钮）。用 allOf 加入与本次输入关联的结果标志，或核对本轮输出；没有可区分的新证据时，报告无法验证。若首张末屏仍在加载，把等待具体结果的步骤编进原生流程，禁止靠回放后反复读屏或重发业务动作来补判成功。必须包含正向成功标志；仅 success=true 且 business=passed 才能判业务通过。unknown、unchecked、旧版文本或没有可核实证据都不能算通过。

列表验收：先检查 info.run.outputs 是否支持相应操作。数量和唯一性分两条传，例如 `outputs:[{stepId:"collect",field:"rows",exactItems:3},{stepId:"collect",field:"rows",uniqueBy:"id"}]`。无结果用 `exactItems:0`，须实际写入空数组。`uniqueBy` 要求非空列表，逐行按自有字段严格区分类型，缺键、空白、null 或复杂值为证据不足，重复为失败。唯一性不证明采全。已知预期集合且 info.run.outputs 支持 exactKeys 时，使用 `outputs:[{stepId:"collect",field:"rows",exactKeys:{field:"id",values:[1,2,3]}}]`。预期键为 1–1000 个互异的非空白字符串、有限数字或布尔值；忽略顺序，严格区分类型，不接受重复行或集合外的键。

采集回放：仅当 info.run.outputs 声明支持时，给 run 传 `outputs:[{stepId:"collect",field:"rows",minItems:1},{stepId:"collect",field:"rows",path:[0,"count"],equals:3}]`。stepId 取实际执行节点 ID。若当前画布（含循环体）不存在该 ID，run 返回 OUTPUT_STEP_NOT_FOUND、outputIndex 和 dispatched:false，不占用验收次数。先回读画布核对节点映射；节点存在不保证本次分支执行或字段写入。标量严格相等，不自动解析字符串。可同时传 expect，全部满足才通过。OUTPUT_UNAVAILABLE 表示证据不足，OUTPUT_MISMATCH 表示结果不符，outputIndex 从 0 起。

本版普通 run 只显示写入字段名和 [redacted]。请通过 outputs 核对实际值。重复完成事件或同字段多次写入无法唯一归因，按 OUTPUT_UNAVAILABLE 处理。

增量观察：session_info 的 screen.since 为 true 时，observe 可传 since（上次 screen# 的整数）。仅当返回头有 since= 时，按位置保留未改行，按 nodes 调整总行数，从 firstRef 连续重编所有行号，覆盖返回的变化行；旧 ref 全部失效。否则使用完整新树。changed=0 只说明压缩描述一致，不证明业务成功。

当 screen.repairHints 可用时，在修复前观察目标页并同时传 pageMemory:true、matchCanvas:true，版本按 screen.autoAppVersion 规则处理。相同设备、版本和页面的另一脚本用同样选项观察，可获得最近七天内独立复验通过并由当前全屏唯一 ID 重新确认的 repairHints 引用。仅作候选，核对意图后预览，不自动执行。

恢复会话时查看 session_info 的 capabilities 行中 compose.libraryCatalog.entries 的 libraryId、id、version、inputs；truncated 为真时目录不完整。仅复用来源已知的模块，签名本身不能证明业务行为。确认 compose.sessionLibrary 后，可在带 library 的请求中显式指定 libraryId:"catalog.v1"。成功写入后，同一编辑器运行器可只传 libraryId、module 和 steps；单纯预览不登记。定义不可覆盖，变更时换新编号；新会话重新提供定义。只缓存可复用的定义，敏感数据不要写入定义。使用 libraryId 时，所有模块（包括本次未调用的模块）都要使用稳定定位，不能保存屏幕临时 ref。
提交前检查整包依赖，包括未调用模块和条件分支中的版本、参数转发及循环依赖；定义顺序不限。确认 compose.library 后，可在同一请求中用 library:[{id:"search",version:2,inputs:["term"],steps:[{input:{arg:"term"}}]}] 定义模块，在 steps 中多次用 {use:"search",version:2,with:{term:"甲"}} 调用。每次展开成独立的原生模块，修改一份不会更新其他副本。
版本为正安全整数，必须精确匹配；id 为字母开头的 1–64 位 ASCII 字母、数字、下划线、点或连字符。inputs 列出所有必填字符串参数，无参用 inputs:[]、with:{}。{arg:"term"} 替换完整字段值，可在嵌套调用的 with 中转发。参数遵循目标字段的原有语义，包括原生变量引用。禁止递归、重复版本和多余参数。重复调用含 read/assign 的模块时，把 as 也参数化并提供不同的输出名。单次最多 100 个定义，展开后仍受原生编排 500 节点限制。旧编辑器需先在调用端展开为普通 module。
确认 compose.assign 后用 {assign:"${term}",as:"query",output:"global"} 创建原生字符串变量。每步只创建一个新名称，引用限参数、本次编排中已可见的输出及当前循环绑定；省略 output 为局部，parent 向上一层，global 全局。assign 不覆盖已有变量。同一 if（包括 if.read）的 then 和 else 可以分别用 assign 给同一新名称赋值。赋值后可跟零个或多个显式 wait，不能跟其他动作。两端必须同作用域且赋值本身均无 expect，不能引用自身。先 dryRun 确认支持，再在合流后复制结果，用共享复制节点的 writeSequence 核对每轮输出。确认 compose.append 后可先在循环外用 {assign:"|",as:"trail",output:"global"} 初始化，再在循环内读取 title 后用 {append:"${title}|",to:"trail"} 追加。目标必须是本次编排中已无条件初始化的全局字符串。只传后缀，不重复引用 trail。追加不会转义分隔符或去重；仅在输入不含分隔符时按分隔符解析，实机核对每次写入及最终全局值。each.element 或 each.from 可能为空，在循环内使用本轮赋值，不能假定循环外必有值。

回放失败时若返回 `writeEvidence.observed`，`0` 表示能唯一定位节点但回执中没有该字段；`null` 表示无法可靠计数（例如节点不唯一）。缺少此诊断时也不能推断写入次数。
确认 compose.read 后用 {read:{id:"demo:id/title"},field:"text",as:"firstTitle"} 生成原生取值节点。field 支持 text、content-desc、checked、selected、enabled。固定页数采集在同一模块内按页使用独立变量，翻页动作加 expect.visible 核对新页标记，再读取 secondTitle。每页分别验证输出；循环内同一变量不能视为数组追加。
确认 compose.readOutput 后，read 可指定 output:"parent"（向上一层）或 output:"global"（全局），省略则留在当前容器。只导出最终值，不会累积每轮结果；需保留每条数据时不可用单个输出变量代替列表。
确认 compose.readItem 后，each.element 的 as:"card" 可在循环内用 {read:{item:"card"},field:"text",as:"cardText"} 读取当前元素自身属性。不能与其他定位条件混用，不能读取子元素或自动追加数组。

复用当前画布：session_info 声明 screen.matchCanvas 后，修改或修复时可在 observe 中传 matchCanvas:true。canvasMatches 最多返回 12 个经当次全屏 XML 唯一匹配的 {stepId,ref}，仅含本次可见引用。每次替换整份提示（包括增量观察），空列表不能证明元素消失。提示不授权执行，也不证明业务成功。
修改已保存脚本时，先在目标编辑器打开原模板。若支持 screen.matchCanvas，把 matchCanvas:true 合并到首次 screen_observe；按目标 stepId 查找当次 ref，核对当前包名、页面和动作意图，再沿用原步骤或预览局部修改。恢复会话、切换设备、应用升级或页面跳转后重新观察，禁止沿用先前的 ref。未命中时先检查局部范围、返回上限和全屏重名，不据此删除步骤或放宽原条件。涉及修复时，保留原始条件和业务断言，按预览差异提交，最后从约定起点独立回放。

局部观察：session_info 声明 screen.withinId 时，可传 withinId（完整 resource-id，精确匹配一个容器），与 since 可组合。scoped=true 仅展示该子树，不能据此断定其他区域元素消失。禁止同时传 image；找不到或不唯一时重新全屏观察。动作仍用全屏检查 requireUnique。

独立验收：session_info 的 run.verificationId 为 true 时，为每个验收样本选一个不含业务数据的 verificationId（1–64 位字母数字、下划线或短横线），与 outputs 或 expect 一起传给 run。仅对可安全重放的流程执行。确认业务不符后沿用原编号和成功条件，修改画布后最多再试两次。NO_PROGRESS 表示画布重复，REPAIR_LIMIT 表示用完次数，REVIEW_REQUIRED 要先人工或独立核对结果，VERIFICATION_CONFLICT 要检查流程、设备与断言。禁止换编号绕过。run.durableVerification 为 true 时使用随机 UUID，同一系统用户在本机重启编辑器后沿用原编号。CHECKPOINT_UNAVAILABLE 表示本次未发出，先恢复存储；未决记录必须核对，禁止跨机器盲重试。旧版仅会话内有效。

中断恢复：若 run.statusViaInfo 为 true，使用 editor 的 info 动作传原 verificationId、expect 和/或 outputs，只读查询。仅 currentVerified=true 表示当前画布通过。lastState=passed 但 matchesLast=false 时先比对版本；unknown 或 not_found 均不能证明未执行。blocked=null 仅表示编号没有触发重放限制，仍需检查安全性与前置条件。

仅在 info 声明 screen.stepBudgetMs 为 true 时，可为 screen_act 传 stepBudgetMs（整数 1–60000 毫秒）。从动作开始计时，目标复核、焦点确认、后续观察与 expect 共用剩余时间。timeoutMs 仍单独限制动作后的 expect。收到 STEP_TIMEOUT 时先核对 structuredContent.action 的 completedSteps 和 outcome，再重新观察，禁止盲目重派。已下发的写操作仍等待回执，实际用时可能超出预算。该参数只用于探索，不会写入原生脚本。

探索时若 screen.guardProgress 为 true，每次 act 传 guardProgress:true，先观察再操作。OBSERVE_REQUIRED 要重新观察；NO_PROGRESS 表示即将第三次进入同一段路径，当前动作未下发，检查弹窗、应用状态或改用其他入口。检测仅覆盖当前编辑器内连续 1–4 步的重复路径，动态 XML 可能干扰识别，不能据此判定业务成功或安全重试。

任务分流：info 的 run.taskKinds 可用时，按需求传 taskKind=create、modify、repair 或 optimize 查询计划，恢复时附原 verificationId 和断言。next 优先于通用 plan。inspect_existing_canvas 要先核对已有工作；review_effects、reconcile_history、review_revision、review_limit 都需核对证据再继续；validate_repair 先重新校验。优化必须保留同条件基线并对比。查询不操作设备，也不代表业务验收通过。

探索预算：若 screen.explorationBudget 可用，每次 observe 和 act 传相同的 explorationBudget，例如 {"id":"route_1","maxCalls":40,"maxMs":180000}，用独立 info 请求传该对象查询余额。首次探索请求开始计时，含失败调用；超限停止并记录原因，禁止换编号绕过。默认限当前编辑器实例，不中止已下发的动作。若 screen.durableExploration 为 true，首次请求起使用唯一 UUID 并在 explorationBudget 中持续传 durable:true，本机同系统用户重启后先用 info 查询原预算，停机时间计入耗时。CLOCK_ROLLBACK 或 CHECKPOINT_UNAVAILABLE 时停止并核对时钟或存储。额度记录不能证明设备操作成功。

当 run.outputPlan 可用时，结构有效且带输出判据的任务预检会返回 outputPlan。按 byStep 中的 stepIndex（画布顶层位置，从 0 开始）为各模块安排输出检查，checks 是对应的 outputs 下标，包含嵌套步骤；unbound 列出全部未找到的下标。一次核对所有缺失引用。没有返回该计划时先检查结构和判据。绑定只说明步骤存在，不能证明分支执行或结果正确。

如果返回了 outputPlan.nested，按 outputIndex 找到原 outputs 中的判据，再沿 path 逐层定位。下标都从 0 开始。例如 {"outputIndex":1,"path":[2,0,3]} 表示第 2 条判据绑定到 steps[2].actions[0].actions[3]。byStep 已包含这些判据，不要重复计数。路径仅适用于当前画布，移动节点后重新查询并核对 stepId。遇到 OUTPUT_STEP_NOT_FOUND 时按 unbound 检查全部缺失引用，保留业务要求。旧客户端没有 nested 时按 stepId 在流程中查找。

回放和设备操作冲突时，先查原任务，保留原 authoringId、verificationId 和业务判据：

- flow_run 返回 dispatched=true、business=unknown、code=REVIEW_REQUIRED 时，操作可能已生效。停止重发和自动修复；按 review_effects 核对设备和执行记录，不能换编号重试。
- lastState=passed 但 actionsChanged=true、currentVerified=false 时，同任务设备动作记录已变化。直接查询提示 reassess_actions，任务规划可能进入 review_revision。即使 matchesLast=true，也只能说明画布匹配。人工核销未决动作不能替代业务验证。
- 以最新任务规划为准，只有 next=review_delivery 且 delivery.readyForReview=true 才进入交付复核。

若 info 返回 outputBinding.code=OUTPUT_STEP_NOT_FOUND，按从 0 开始的 outputIndex 核对 outputs 对应的步骤引用。面板序号从 1 开始。先核实画布和业务目标，再用原任务编号重新预检；保留已有成功标准，优先处理未决操作与回放历史。

若 run.preflightCriteria 为 true，先从业务目的提取可见成功标志和明确输出约束，随 taskKind 传给 info 预检。带 authoringId 和业务判据时，编辑器可在当前流程、设备和任务下登记任务类型、判据及证据类别的本地摘要，不操作设备或修改画布。只查询任务进度时省略判据；恢复验证时沿用原任务编号及原始判据，不能用新编号绕过冲突。每个可选成功路径都要有可见证据，不能仅凭加载消失判成功。criteria.configured 仅说明已配置且断言语法通过，不能替代独立 run；正式验证沿用相同的 expect 和 outputs。

若返回 ACTION_REVIEW_REQUIRED，向用户提供原 authoringId 和已知操作上下文，请用户在原流程、原设备的 AI 协作面板暂停协作，输入任务编号并核实全部未决影响。无法逐项确认时取消。人工核对只解除该项回放限制，不证明业务成功，也不允许重发原动作。用户恢复协作后重新观察设备，查询任务进度并检查其他阻断原因。

循环作用域：循环输入先按外层作用域解析。envParam、idxParam 和 condBox.envParam 在本循环体及嵌套体可见，退出后恢复外层绑定。遇到未声明变量，先核对报错节点和所属循环，不要用同名空参数掩盖越界引用。resultField 的静态声明不保证该分支实际执行，采集仍需用 outputs 验证。

遇到 before a successful write 警告，核对消费节点之前的每条路径，尤其是失败、跳过、首次进入和循环零次执行。可将消费节点移入成功分支，或按业务规则提供有效默认值。该检查按图上的成功出口推断，不能替代实际写入证据。

当 info.compose.each 包含对应模式时，使用 {"each":{"rows":["a","b"]},"as":"row","idxParam":"i","steps":[{"input":"${row}"}]} 按行遍历，或 {"each":{"element":{"id":"app:id/card"}},"as":"card","steps":[{"key":"back"}]} 表示原生匹配元素循环（示意结构，按实际业务替换循环体）。as 必填，idxParam 可选且不同名。rows 为非空单行字符串数组，每项禁止首尾空白和换行，保留顺序和重复。元素遍历不自动滚动、去重，也不自动限定循环体中其他选择器的作用域。

若 info.compose.elementMaxItems 可用，元素循环可写 {"each":{"element":{"id":"app:id/card"}},"as":"card","maxItems":10,"steps":[{"wait":{"desc":"Catalog"}}]}。maxItems 与 each 同级，必须为 1–1000 的整数，默认 1；仅设置原生循环次数，不保证有足够匹配项。rows 不接受该参数。

当 info.compose.each 包含 from 时，使用 {"each":{"from":"terms"},"as":"term","steps":[{"input":"${term}"}]} 引用已声明的列表数据源。from 填变量名，不带 ${}，避免与 as、idxParam 重名。与 rows、element 互斥，不支持 maxItems。编辑器会将以 ${ 开头、以 } 结尾的整段行文本解释为变量，编排时拒绝这种歧义。实际迭代次数需核对引擎事件。

回放失败时读取可选 diagnosis.next。inspect_step：按 stepId 检查失败节点；inspect_engine：检查引擎终态；reconcile_execution：先核对原执行记录，不自动重放；inspect_write：检查生产节点是否执行、是否重复写入和字段路径；compare_collection：按 outputIndex 核对列表范围、停止条件和去重；compare_value：核对来源与类型；compare_screen：核对末屏与预期；inspect_capture：检查采集通道。保留原验收条件。旧版无 diagnosis 时按 code 定位。

定位修复：调试时若 flow_run 返回 repairPreview，确认失败原因并核对原画布后，原样传入 flow_edit 预览。核对仅移除失效 index-path，保留身份与范围，使用返回的 previewId 和相同 ops 提交。确认初始环境已恢复且可安全重复后，按原条件做独立验收。若已有 verificationId 且报 REVIEW_REQUIRED，原执行结果待核实，停止派发，禁止更换 ID 或省略 ID 绕过；只有已确认业务失败且尚有修复次数时，才按原 ID 和条件复验。

修复建议的 update_step.expectedCondBox 是诊断时的定位快照。预览与提交须原样保留；SELECTOR_CHANGED 表示原条件已变化，丢弃建议并重新观察，禁止删除前提后重试。

session_info 声明 compose.eachFromCount 后，已知输入条数时可在 each 同级传 count，例如 `{each:{from:"terms"},count:5,as:"term",steps:[{input:"${term}"}]}`。count 仅适用于 each.from，整数 1–10000，表示固定次数，不是上限；未知条数不要猜测，须通过结果断言核对完整性。

多列有序断言：`{"stepId":"collect","field":"result","path":["rows"],"orderedRows":[{"title":"A","price":3},{"title":"B","price":5}]}`。按数组原顺序、行数、指定列名和 JSON 标量类型逐格匹配。预期为 1–1000 行，每行相同的 1–16 列，每条规则最多 4096 格；允许重复行和 null，长整数须用字符串。额外实际列忽略，缺列或不可靠数字不能通过，确定错配优先于证据不足。仅用于单次成功写出的数组，不负责生成采集节点。flow_run 和带 verificationId 的 session_info 都需声明 outputs 的 x-pmock-orderedRows=true；不支持时不降级为仅检查行数或主键。

有序主键断言：outputs 中的 orderedKeys:{field,values} 严格比较 1–1000 个不重复的有类型主键。CLI 对 flow_run 和按 verificationId 恢复的 session_info 检查 outputs 的 x-pmock-orderedKeys=true。缺少该能力时在派发前停止，不能改为无序 exactKeys 代替。

逐次写入断言：同一节点、同一字段用 writeSequence 核对 1–1000 个有类型的标量，允许重复，不带 path。flow_run 和携带 verificationId 的 session_info 均要求 outputs 声明 x-pmock-writeSequence=true，旧版缺少能力时停止派发。证据不足（OUTPUT_UNAVAILABLE）应核对回执和写入次数；确定不符（OUTPUT_MISMATCH）应检查顺序和值。需要验收最终集合时，另用独立数据源核对集合。

**长 ID 校验**：订单号、商品 ID 等从采集开始就保留为字符串，`equals`、`exactKeys`、`orderedKeys` 的预期值也使用字符串，如 `{"orderedKeys":{"field":"id","values":["9007199254740992","9007199254740993"]}}`。超出 ±9007199254740991 的整数判据会在回放前被拒绝。若 `uniqueBy` 或键集合、顺序校验缺少可靠的键，回到采集步骤读取原始文本。已舍入的数字转成字符串无法恢复原值，不要改用行数代替 ID 校验。

### 动态列表观察（仅探索）

首次单独调用 screen_observe，参数示例：

```json
{"listProbe":{"containerId":"demo:id/orders","keyId":"demo:id/order_no","endId":"demo:id/footer_end","reset":true}}
```

每次自行滚动后保持三个完整 ID 不变，省略 reset。每个编辑器 runner 只有一个内存游标，换设备、包、查询、任务或重连均应重新开始。仅选每行一个稳定、唯一、非敏感文本键；去除首尾空白，单页重复、空值、密码键均拒绝。fresh 是当前容器可见键序列中新键的零基位置，不能作为操作 ref；操作前重新普通观察。repeated 为本窗口已见数，distinct 为累计不同键数，observations 为观察次数。最多 100 次观察、10000 个不同键。

advanced 表示新键；无新键一次 waiting、连续两次及以上 stalled，停止盲目滚动并核查加载状态。end_marker 仅表示检测到容器内唯一可见终页标记，仍要处理同窗口 fresh。此接口不滚动、不生成执行节点。独立回放用外部预期键与 exactKeys 或 orderedKeys 核对；未知全集需独立数据源，否则完整性未验证。

双元素滑动（compose.elementSwipe）：{"swipe":{"from":{"id":"demo:id/lower"},"to":{"id":"demo:id/upper"}},"durationMs":400,"expect":{"visible":{"id":"demo:id/next"}}}。起点和终点分别编译为原生 type 3 的 condBox 和 condBox2，posType 和 posType2 均为 1。时长为 100–10000 毫秒整数，默认 400。目标须同时可见且分别唯一命中不同节点，滑动后等待此前不可见的目标。该动作本身不去重或判断终页。

实机限制：两台 Android 15 测试机在设置列表中独立回放双元素滑动时，均曾误点起点并进入详情页。`compose.elementSwipe` 只表明支持编排。`swipe` 和 `scrollUntil` 应避开可能触发提交、删除或付款的起点。先在无副作用页面独立回放，核对仍处于原列表且出现滑动前不可见的新条目。若进入详情页，停止重试并报告失败；不要以探索时方向滑动成功代替脚本验收。


有序备用定位（需 session_info 返回 compose.fallbackTap）：

若另有 compose.fallbackTapAnyOf，可以在同一次点击后等待 2–8 个不同结果，共用一个超时。例如：

```json
{"tap":{"id":"demo:id/search"},"fallback":{"desc":"Search"},"expect":{"anyOf":[{"visible":{"id":"demo:id/results"}},{"visible":{"text":"No results"}}]},"timeoutMs":5000}
```

每个结果标记都必须与主备按钮独立。等待结束后按实际页面分支，空结果是否成功由业务判据决定。没有该能力时使用显式 if.visible 选择点击，再接公共 waitAny（需支持 waitAny）。单结果示例：

```json
{"tap":{"id":"demo:id/search"},"fallback":{"desc":"Search"},"expect":{"visible":{"id":"demo:id/results"}},"timeoutMs":5000}
```

先判断主定位可见性，再执行主点击或备用点击，最后共用一次结果等待。timeoutMs 仅控制结果等待；主点击失败或结果超时不会触发第二次点击。只用于已核实的同一业务动作。最近观察中任一定位多命中、两者指向不同节点或与结果标记重合时拒绝编排。未观察到的页面不能靠编译证明唯一性；应先等页面就绪，分别验证两种布局及双缺失场景。双缺失时仍会尝试按备用定位查找，须检查执行记录和业务结果，不能把已有标记当作成功证据。

有界滚动示例：{"scrollUntil":{"visible":{"id":"demo:id/end"},"from":{"id":"demo:id/lower"},"to":{"id":"demo:id/upper"}},"maxSwipes":3,"timeoutMs":5100}。每次先检查标记，命中直接跳到最终等待；未命中滑动，最后一次后强制等待。生成 2 × maxSwipes + 1 个原生节点，最多 20 次滑动；timeoutMs 是最后的等待时长，并非每次滑动后的加载等待。仅适合端点稳定、标记持续可见的页面。

scrollUntil 的 visible 必须与 from、to 分别指向不同元素。编译会拒绝与任一端点相同的选择器；有最近观察树时，编译也会拒绝两个端点或标记与端点命中同一节点的不同选择器。未观察和后续页面仍需独立核验。

最近观察中，swipe 和 scrollUntil 的任一端点命中多个有界节点，或两个端点落在相同的整数中心像素时，编排拒绝写入。尚未出现的端点需在对应页面另行核验。

列表游标恢复：新一轮 reset:true 已开始解析但首屏无效，或观察到设备、包名、列表配置与已有游标不符时，旧记录作废。回到原列表也须从首屏 reset:true 重新开始。


### 可选的有限定位修复

仅在明确授权且可安全重复执行的测试流程中使用。确认 session_info 的 run.boundedAutoRepair 为 true 后，向 run 传入 `{"autoRepair":true,"replaySafe":true,"expect":{"visible":{"desc":"Finished"}}}`，将 Finished 替换为实际业务完成标志。最多执行三次、修复两次；不要混用 verificationId。发生超时或 review_required 时检查原画布和设备，不能直接重发。rolled_back 表示定位已恢复，不表示业务成功。旧客户端不支持时停止并提示升级。

单目标编排：tap、double_tap、long_press 和指定 target 的 input 在最近全屏快照上命中多个元素时拒绝写入。withinId 只缩小观察输出，不能限制引擎点击范围。请改用全屏唯一的稳定属性或新的唯一 ref。each.element 可匹配多个元素。未出现在快照中的后续页面需另行实机验证。

确认 session_info 的 compose.compoundTarget 后，可用 {"tap":{"id":"demo:id/button","text":"Confirm"}} 同时精确匹配两个属性。id、desc、text 可组合，ref 只可单独使用。旧版请用唯一稳定引用，不可拆为多次点击。多个属性仍匹配多项时单目标动作拒绝编排。

当 session_info 声明 compose.scopedTarget 时，可在观察后使用 {"tap":{"withinId":"app:id/dialog","desc":"Close"}}。适用于单次 tap、double_tap、long_press、input.target 和 read。容器必须唯一，内部仅一个匹配后代，且能转成全屏唯一的稳定原生条件。withinId 只在编排时筛选，不是运行时父子关系约束。若业务必须依赖父子关系，请勿用此能力代替。

多状态等待：例如 {"waitAny":[{"text":"第 2 页"},{"text":"加载失败"}],"timeoutMs":5000}。候选为 2–8 个不同的 id、text 或 desc 定位对象，任一组满足即继续（原生 type 99）。紧接 if.visible 判断失败状态，最多重试一次，再等待目标页确认；只选加载前不存在且加载后持续可见的标记。先 dryRun，旧端不支持时停止并说明，不要把多个等待串联代替“或”。实机需核验超时路径。

### 优化任务的配对证据

对已保存流程在修改前用同一 authoringId、设备和业务判据查询 optimize 的 session_info，保留 comparisonTarget.baseline。不同版本独立通过后再以原任务和 verificationId 查询 candidate。摘要只用于匹配，不能代替原脚本。compare 表示等待对比或复核；unmeasured 不能声称提速。由可信本地宿主按预登记条件至少采集五对，v2:dispatch-to-terminal 只计独立调用至终态响应，旧记录不得混入。核对 comparison 的两组耗时和变化方向，零或负降幅不能报提速。该数据不代表 Agent 编写耗时。

优化复核：仅匹配当前独立验证版本且本地配对回执为 faster 时，才从 compare 进入 review_delivery；检查 delivery.readyForReview 后再请用户复核。持平、变慢、缺失或损坏时保留 compare。进入复核不等于已经保存。

优化采集前后用同任务 session_info 的 comparisonCurrent 核对当时实际画布摘要，必须等于预登记的 comparisonTarget.baseline 或对应的 candidate。comparisonTarget 本身不是当前画布。缺失或不匹配时停止，不得用目标值填充实测值。仅有 comparisonCurrent 不证明业务通过、环境已重置或可以交付。

恢复已固定的原版后可能仍为 review_revision。仅由本地 editorReplayHost 检查原版摘要及 reassess_canvas 等条件用于计时。原版没有继承候选的通过状态，不得据此交付或重发原验证。

### 自动修复回执：区分复核原因和业务结果

当 `autoRepair` 与 `replaySafe` 均为 true 时，先读 status、code 决定能否继续，再读 business 和输出证据解释本次结果。以下字段按需返回，旧版本缺少字段时不要推断成功。

- status=review_required、code=REVIEW_REQUIRED：停止自动重放。engine=success 仅说明引擎执行完毕。不要自动回滚草稿、换一个标识重发或将修复收录为已验证经验。
- outputCode=OUTPUT_MISMATCH、business=failed：本次写入的数据与断言不符。用 outputIndex（从 0 开始）定位原 outputs 数组中的规则，用 diagnosis.stepId 定位写入步骤。检查提取逻辑和业务条件，保留原验收标准。
- outputCode=OUTPUT_UNAVAILABLE、business=unknown：没有足够的写入证据。先检查目标步骤是否执行、是否多次写入、字段和路径是否存在。不得把缺失字段视作空列表或零条结果。
- blockedBeforeReplay 标识下一次重放在派发前被拒绝，例如 START_STATE_MISMATCH、MARKER_ALREADY_VISIBLE 或 EVIDENCE_UNAVAILABLE。此时 dispatched=true 和 engine、failedStepIds 描述先前的执行，dispatchCount 是实际派发次数，repairs 是本轮已应用的修复次数。重新观察设备和草稿，勿把拒绝计入引擎执行次数。

例如 dispatchCount=2、repairs=1、engine=success、outputCode=OUTPUT_MISMATCH、outputIndex=0 表示第二次执行后第一条输出断言失败。汇报步骤、断言序号和原因即可，不回显采集内容、预期值或原始页面。

## 模块说明（可选）

仅当 session_info 返回 compose.guidance=true 时，在 flow_compose 顶层与 module、steps 并列传 `"guidance":{"purpose":"查询订单","prerequisites":"已打开订单页","onFailure":"核对筛选条件，避免重复提交"}`。仅允许这三个字段，均为非空字符串，每项最多 500 个字符。变更说明需重新预览。说明保存在编辑器元数据中，模板使用者可见，勿填写敏感信息。前置条件不会自动检查，建议不会自动执行；需要运行的判断、分支和断言必须显式定义。

`flow_compose` 成功预览和应用时，若返回 `nativeNodesAdded`，它表示新增的原生动作节点数，包含嵌套分支和生成的等待，每个节点只计一次。它不表示执行次数或耗时。旧版本缺少字段时按未知处理。

`flow_compose` 的 `actionRange` 表示完整运行一次的高层叶动作次数范围（`min`、`max`），在模块库展开后计算。固定循环及静态行数按次数展开，分支取范围；不包含判断、内部等待和重试。动态列表或数值溢出时为 null。旧版本可缺失此字段，不得用原生节点数代替。

导航提示有效期：支持 routes-v3 的编辑器对每一步从学习时起独立计时 7 天。重复读取不续期；观察到矛盾结果后，该步在原期限内停用。旧版无学习时间的提示需重新验证。多跳规划仅提供下一步建议，每次到达后重新观察并使用新 ref；没有提示时按当前界面探索，不推断目标不可达。

MCP 错误：isError=true 时可选 structuredContent.failure.code/category。review 表示先核实结果，context 需刷新会话或页面，conflict 需读回版本，request 需检查参数，evidence 表示证据不足。缺失、unknown 或其他类别均不得据此推断未派发或自动重试。保留 content 原文及独立回放业务判据。桌面端 NO_SESSION、SESSION_REQUIRED、SESSION_NOT_FOUND 归为 context，重新列出会话后核对目标。EDITOR_UNAVAILABLE 属于 review：编辑器可能已收到操作，先查询原回执并核对设备与画布，禁止因缺少 action 而直接重发。

screen_act 错误可附 structuredContent.action。dispatched 表示本次是否已下发，completedSteps 只计已确认完成的步骤。outcome 为 not_dispatched、unknown、failed 或 succeeded；actionSucceeded 仅在 succeeded 时为真。observed 指后续观察，recorded 指写入草稿。expectationMet 为 null 表示没有判定；最后一次读取过期、没有有效画面时返回 null，不计导航失败。false 表示有效画面未命中；旧版可能在 observed=false 时也返回 false，此时按未知处理。true 必须有成功动作和新观察。录制或读取失败时，手机动作仍可能成功。旧版、提前拒绝或回执矛盾时 action 可缺失；缺失不表示未派发。核对原 actionId、设备及草稿，禁止据此重发。

回放分类：BUSINESS_ASSERTION_FAILED/business 表示业务断言不满足，原始报告保留详细原因。EVIDENCE_UNAVAILABLE/evidence 和 REVIEW_REQUIRED/review 均不能证明业务失败或操作未执行，先核对原回执与设备，不自动重派。

executed 是已确认的步骤数，executed=0 也可能已派发回放。即使页面已满足目标，若状态为 review_required，先核对原任务和设备，禁止据此自动重派、自动修复或宣告通过。

仅当 session_info 的 screen.autoAppVersion 为 true 时，pageMemory:true 省略 appVersion 才会查询当前设备的已安装版本。查询失败或超时返回 unavailable，仍可使用当前观察；不使用旧历史。自动识别与显式版本的历史互相隔离，同一任务保持一种方式。旧宿主未声明该能力时，省略版本使用未分版历史，不可据此确认当前构建。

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

当 session_info 声明 compose.inlineMain:true 时，可传 `{"module":"[主流程] demo","inlineMain":true,"steps":[{"key":"back"}]}` 直接追加到现有唯一、同名且执行一次的主流程。先 dryRun，moduleId 和预览指向整个主流程。不可与 after、branch、guidance 或直接导出合用；需要独立作用域、模块调试或旧端兼容时省略 inlineMain，使用命名分组。已生成的步骤仍是原生节点。

当 session_info 声明 compose.gestureWaitBudgetMs:true 时，scrollUntil 可用 gestureWaitBudgetMs 替代 timeoutMs。例：最大滑动 3 次，每次 durationMs 为 400（默认），预算 6300 毫秒，则原生最终等待固定为 5100 毫秒。预算必须是安全整数，扣除 maxSwipes × durationMs 后须剩余 1–60000 毫秒（含边界）；两个字段互斥。提前命中不会把省下的时间加回等待。设备通信、查找、条件判断与调度耗时未计入，不能承诺实际截止时间。旧端可显式用同样的差值填写 timeoutMs。

当 session_info 声明 compose.relativeTo:true 时，先观察，再编排示例 `{"tap":{"desc":"Close","relativeTo":{"anchor":{"text":"Title"},"side":"right"}}}`。anchor 用 id、text、desc 精确条件，side 可选 left/right/above/below。左右要求纵向投影重叠，上下要求横向投影重叠，目标在指定方向完全越过锚点边界。仅用于单目标动作或读取，不能与 withinId 混用。锚点和方向候选都须唯一且非密码，候选还须能生成全屏唯一、非脆弱的原生条件。相对位置仅在编排时核验；若业务要求每次运行都核对空间关系，不能据此承诺。旧端使用已验证的唯一原生条件；有歧义时停止。

relativeTo、withinId：提交与直接写入时，编辑器会额外读取一次页面并重新编译核对定位。读取失败、目标变化或画布冲突时返回 PREVIEW_CONFLICT，重新观察并重新预览；不要复用旧凭据。此检查只覆盖写入前的快照，不能保证独立回放时的位置关系。

### 模块隔离调试 / Isolated module replay

先用 `get` 的 `view: "outline"` 取得模块 ID，再用 `run` 调试，例如 `{"moduleId":"collect","expect":{"visible":{"text":"完成"}}}`。将 collect 替换为实际 ID。运行会重置变量；依赖上游赋值或外层迭代的模块应先准备输入。只可附加 expect、outputs 和会话选择参数。检查返回的 scope、moduleId 和 report，`fullFlowVerified: false` 表示仍需另做整图独立回放。旧版桌面未声明支持时停止，禁止删除 moduleId 后自动重试；收到 REVIEW_REQUIRED 时先核对设备状态。

Use an outline module ID with run. This executes the selected native loop with fresh variables. Check the module report separately; a full replay is required for delivery. Never retry without moduleId when capability negotiation fails.

### 动作回执的歧义处理

CLI 只读取协议定义的字段。structuredContent 内 action 重复、大小写不符或动作内已知字段存在歧义时，丢弃该动作回执，保留有效的 failure 分类。failure 本身或其 code、category 有歧义时，丢弃整份可选元数据。两种情况均保留原始正文和错误标记。缺少回执不能证明未派发；先按原请求编号核对执行结果，无法确认时转人工复核，不要重新点击或输入。

命令行 `rpa editor` 和 `rpa screen` 的业务失败仍通过标准输出提供 JSON 结果。业务错误默认静默，不依赖标准错误获取诊断。请检查 JSON 的 isError、content 和可选的 structuredContent.failure、structuredContent.action。若 actionSucceeded 为 true 而 recorded 为 false，手机动作已成功，但未录入脚本，先核对画布和设备状态，避免重复执行。自动化调用方应按退出码和 JSON 判定，避免解析诊断文案。原始 JSON 可能包含页面内容，请按需保留。

CLI JSON 与 MCP 返回相同的失败分类：成功响应忽略残留的失败信息；分类缺失、冲突或格式错误时省略 structuredContent，不输出空错误码。请以 isError 和原始内容为准，缺失分类不代表动作未执行。

### 长编号与数字参数

编辑器 CLI 与 MCP 在派发前检查嵌套对象和数组中的数字，超出 ±9007199254740991 的数值会被拒绝。订单号等需要逐位保留的标识符从一开始就传字符串，例如 `"9007199254740993"`。已经舍入的数值不能靠事后转字符串恢复；需要精确小数时同样使用协议允许的字符串字段。

CLI 与 MCP 拒绝同一 JSON 对象内重复的参数名，包括转义后同名的字段，防止 dryRun、目标或业务断言被后值覆盖。不同步骤可重复使用相同字段名。调用端序列化前已覆盖的值无法恢复。

### 多窗口目标选择

`rpa editor` 和 `rpa screen` 可以通过 `--session-id` 或 JSON 的 `sessionId` 指定编辑器。两处都传时必须是完全相同的字符串。冲突时 CLI 在预览和派发前以退出码 2 拒绝，错误不打印窗口编号。切换窗口时重新读取目标窗口状态，使用该窗口的预览凭据。

CLI 的 `rpa editor` 和 `rpa screen` 每次调用最多各传一次 `--json` 和 `--session-id`。空格和等号写法混用也算重复，命令在派发前拒绝。JSON 内的 `sessionId` 与显式窗口编号必须一致。

备用点击的每个结果条件都应独立于主备按钮。例如按钮用 id 和 text 联合定位，结果只检查相同 id 时，即使没有页面快照，编排也会拒绝。可以检查同一 id 上新的状态文字，或使用独立的结果元素。

scrollUntil.visible 不能只复用 from 或 to 已经要求的属性。例如 to 为 id 和 text 的组合，visible 只要求相同 id 时会在编排前被拒绝。选用独立末页标记或新的状态文字。

滑动的两个端点必须能分别唯一定位到不同元素。不能一端只用行 id，另一端使用相同行 id 加文字；应给两端分别补充可区分的文字或描述。

Go MCP 在桌面实际操作请求断连或响应无法确认时返回 REVIEW_REQUIRED/review。若原操作有 actionId、verificationId 或修复票据，先在原会话核对相应回执；缺少 action 不能证明未执行，禁止盲目重发。

### 采集修复后的重试起点

遇到 `blockedBeforeReplay: REPLAY_START_UNVERIFIED`，保留原始失败步骤和 `dispatchCount`，先读回当前草稿和设备页面。`repairs: 0` 时不要假定修复已提交；若有 `collectionReview.preview`，它只用于预览。`repairs > 0` 时草稿可能已改，不能重复提交旧预览，也不能把修改成功算成回放通过。确认前次操作无重复副作用后，按已验证的导航路径恢复起点；使用 `appeared` 时先确认目标尚未出现，若指定 `from` 还须确认起点标记可见。无法确认就停止重试并报告。恢复后保留原页面断言和 `outputs` 完整回放，核对修复步骤确实执行、引擎成功、页面及输出均通过。

例如，首次从设置首页进入连接偏好页后，采集失败但目标页仍可见。此时不能把末页当作首页重新执行导航，不能删除 `appeared` 或 `from` 使检查通过。`dispatchCount: 1`、`repairs: 1` 表示已确认一次派发和一次修复，不能据此推断修复后的第二次派发已经发生。

### 采集修复后返回起点

采集定位修复依赖当前协作会话中已验证的完整回放。关闭协作、切换目标或编辑器重载后基准失效。遇到 `collectionBlocked=NO_BASELINE` 时先检查失败步骤和当前草稿，保留未保存的修改。仅在可安全重放且有可信旧版本时，在同一设备、同一流程用相同的 `expect` 和 `outputs` 完整回放已知正确版本，确认业务及输出通过后再预览并重新应用待测改动。没有可信版本时，重新观察页面并局部修正定位，再独立验证。禁止用失败脚本反复重试来建立基准。

仅在已验证且允许按返回键的测试路径上，采集修复可显式附加 `returnViaBack: [{"visible":{"text":"Settings"}}]`。需同时提供 `autoRepair:true`、`replaySafe:true`、`expect` 和非空 `outputs`。每项描述按一次 Android 返回键后应出现的页面，按顺序填写 1–4 项，标记须互斥，最后一项必须对应原始起点。仅对完整流程使用。旧版编辑器未声明支持时停止，不要移除参数后自动重发。 出现 `REPLAY_START_UNVERIFIED` 时先核对草稿、当前页面和派发次数；修复可能已写入，不能把它当作回放成功。

### 可选的本轮读取判断（compose.guardedRead）

仅在 session_info 的 compose.guardedRead 声明支持所需字段时使用。例如：

```json
{"if":{"read":{"text":"Connected devices"},"field":"text","as":"caption"},"then":[{"assign":"via|${caption}","as":"relay"}],"else":[{"assign":"NO_VALUE","as":"missing"}]}
```

字段限 text 和 content-desc。if 内沿用 read 的定位规则，as 必须唯一，不允许 output，两个分支都须有步骤。读取名限 then 使用，不能在 else 或合流后继续消费。编译器在每轮读取前用 __PMOCK_MISSING_变量名__ 重置槽位，通过原生 EQ / NOT_EQ 两个出口分流，不依赖 AI。标记未被覆盖或真实值等于标记时走 else；若引擎实际写入空串，则不等于标记。此判断不能代替非空校验，也不处理读取节点本身的执行错误。旧端不支持时，保留原 read 语义，不能用旧值证明本轮成功。
