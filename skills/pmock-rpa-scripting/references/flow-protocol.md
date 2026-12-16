# PMOCK RPA MCP 流程协议速查

以当前 `pmock-cli mcp` 的实际返回为准；本文件用于避免常见的结构性错误。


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
