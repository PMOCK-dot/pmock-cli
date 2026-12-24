# PMOCK RPA MCP 流程协议速查

以当前 `pmock-cli mcp` 的实际返回为准；以下示例只说明协议结构。步骤 ID 从 `editor get` 核对，页面元素从目标手机的 `screen observe` 核对，不直接套用示例。

## 节点动作码

`add_step` 的 `step.type` 是协议动作码（数字），不是编辑器里的 `NodeType` 字符串。每个节点的适用场景、区分方式和关键字段见 [node-selection.md](node-selection.md)。

特别注意：

- 点击 `1`、双击 `2`、滑动 `3`、拖动 `4`、输入 `5`、长按 `6`、APP 操作 `7`、按键 `10`。
- 手势优先元素定位（`posType:1` + 有效 `condBox`），也可根据场景选固定坐标（`posType:2`）或随机范围（`posType:3`）。先核对当前动作支持的模式和字段。
- `type:99` 有两种用途：带有效 `condBox` 等待元素，不带 `condBox` 按时长等待。按意图填写条件或时长。
- IF 使用 `101`，循环使用 `1000`，退出循环和开始/结束使用 `0`。
- IF 和循环分别用 `add_if`、`wrap_loop` 创建，不要手工拼内部结构。

## 工具角色

| 简写（editor = `pmock_rpa_editor`，screen = `pmock_rpa_screen`） | 用途 |
| --- | --- |
| `editor sessions` | 列出开启了“AI 协作”的编辑器会话 |
| `editor info` | 查看流程名、手机和屏幕尺寸 |
| `screen observe` | 读取当前 UI 树；树为空时可加 `image: true` |
| `screen act` | 在真机执行一个动作；可用 `record` 加入流程 |
| `editor get` | 读取当前流程的紧凑协议视图 |
| `editor edit` | 直接修改当前流程，可批量增改节点、连线、设置变量和创建循环 |
| `editor validate` | 检查结构、分支、作用域、变量和协议问题 |
| `editor run` | 在真机运行整条流程并返回每步状态 |
| `editor save` | 请求用户确认保存模板；用户可能拒绝 |

## 调用顺序

新建或改变业务规则时，先与用户[确认业务流程](../SKILL.md#先和用户确认业务流程)：简单业务用一行箭头说明，复杂业务画图核对分支。确认前可以只读检查，不执行 `screen act`、`editor edit`、`editor run` 或 `editor save`。两种情况下，页面交互都须在手机上逐步核实。

- `editor sessions` → `editor info` → `editor get`：确认目标并记录原图。多会话无法区分时先澄清。只读排查到此可结合报错、`screen observe` 或 `editor validate` 分析，不能写入、试跑或保存。
- 新增或改动页面交互时，逐步执行 `screen observe` → 经授权 `screen act`（`record:false`）→ `screen observe` 核实结果 → `editor edit`。用户手动操作时也要观察前后状态。只改变量声明等不涉及页面交互的字段时，核对原图后可直接编辑。
- 等待、读取和 IF 的页面条件必须来自实际到达的页面。没有操作授权、无法唯一定位操作目标或结果不明时，暂停并说明缺失的证据，不预写后续页面和未走过的分支。
- 明确授权[录制](#screen-act-的录制参数paramsrecord)时，操作和写入同步发生，仍须观察结果，不能重复添加。每批写入后先 `editor get` 对照实际差异，再 `editor validate` 检查结构。**即使写入返回错误，也可能已改变当前流程**，不要重发整批。回读失败、发现意外改动或校验未通过时，不继续运行或保存。
- 参数不明时按顶层 `describe:true` 查询当前动作。不能假设有局部运行、自动修复或额外查询参数。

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
| `99` | 等待元素（带有效 `condBox`）或等待时间（无 `condBox`，指定时长） |
| `101` | IF 条件 |
| `1000` | 循环体 |

不要使用 `type: 100`；编辑器无法加载它。不要手工生成循环体，使用 `wrap_loop`。

## editor edit 操作

调用 `pmock_rpa_editor`，将下方每个操作对象放在 `params.ops` 数组中。例如，在确认目标流程和页面元素后添加一个等待元素步骤：

```json
{"action":"edit","params":{"sessionId":"e7","ops":[{"op":"add_step","step":{"type":99,"name":"等待搜索框","condBox":{"condList":[[{"field":"resource-id","op":"EQ","value":"com.app:id/search"}]]}}}]}}
```

将会话和元素 ID 换成实际值。下列片段展示单个操作或一批 `ops`，不要把数组再嵌套一层。

所有操作按数组顺序执行，整批只产生一条撤销记录。新增步骤可用 `after: "$prev"` 引用同批上一个新增步骤。

### add_step

```json
{
  "op":"add_step",
  "after":"existing_id",
  "branch":"ok",
  "step":{
    "type":1,
    "name":"点击搜索",
    "posType":1,
    "condBox":{
      "condList":[[{"field":"resource-id","op":"EQ","value":"com.app:id/search"}]]
    }
  }
}
```

- `after` 省略时接在当前主线链尾。局部插入时明确指定原步骤和出口，避免影响其他开放分支。
- `after` 是 IF 时必须指定 `branch`：case 序号或 `"else"`。
- 普通步骤用 `"ok"` / `"fail"`。
- 手工添加手势时按定位模式填全目标字段。滑动核对起止位置和方向，拖动另核对要移动的对象及目标区域。
- 等待元素要有有效 `condBox`；等待时间按当前协议明确时长和单位。只写 `type:99` 无法说明期望的等待行为。

### add_if

示例：同一作用域内已有 `guard_ready`（等待“关闭按钮或搜索入口”）→ `search_ready`（等待搜索入口）。在这条成功边上插入 IF，再只给第一个 case 加关闭动作。以下两项按顺序放入同一批 `params.ops`；须先在真机上核实弹窗、关闭动作和搜索入口，再将示例 ID 和元素条件换成实际值。

```json
[
  {
    "op":"add_if",
    "after":"guard_ready",
    "branch":"ok",
    "id":"guard_popup",
    "name":"可选弹窗",
    "cases":[{"condBox":{"condList":[[{"field":"resource-id","op":"EQ","value":"com.app:id/close"}]]}}]
  },
  {
    "op":"add_step",
    "after":"guard_popup",
    "branch":1,
    "step":{
      "type":1,
      "name":"关闭弹窗",
      "posType":1,
      "condBox":{"condList":[[{"field":"resource-id","op":"EQ","value":"com.app:id/close"}]]}
    }
  }
]
```

- `cases` 必须非空。每个 case 只能给 `condBox` 或 `variable` 之一（也接受 `element` 简写）。`branch:1` 是第一个 case。
- 不填 `to` / `else` 时继承插入前的后继；显式 `null` 代表结束该路径，不能用来表示“跳过关闭并继续搜索”。显式目标必须与 IF 同层。
- 回读检查 `condList[0].ifOk` → 关闭 → `search_ready`，`ifFail`（else）→ `search_ready`。IF 自身的 `ifOk` 不用。

### 局部修改

1. 用 `editor get` 记录原参数和入口 `headerIdx`，按 `idx` 追踪成功、失败、跳过、IF 各 case 和 else。检查循环体的 `actions`、入口和退出后的后继，核对目标步骤的 `id`、作用域及所有入边和出边，不按数组顺序猜执行路径。
2. 涉及新页面、定位条件或交互变化时先按[调用顺序](#调用顺序)在手机上核实。优先用 `update_step` 只改目标字段。插入步骤时明确同层的 `after` 和分支，确保新步骤接回原后继。协议无法表达时保留原图并说明限制。
3. 每批 `editor edit` 后用 `editor get` 对照原图，核实参数、循环边界和各条路径（包括失败清理路径），再用 `editor validate` 校验。出现意外差异时停止后续写入、试跑和保存，说明差异，不用整图覆盖修复。

### update_step / remove_step / connect

- `update_step`：`{op:"update_step", id:"...", patch:{...}}`，按字段合并。
- `remove_step`：删除后，原本进入它的步骤会改走它的后继（IF 走 else）。
- `connect`：`{op:"connect", from:"...", on:"ok"|"fail"|case序号|"else", to:"step_id"|null}`，只允许同作用域目标。

### set_params / remove_params

```json
{"op":"set_params","params":[{"name":"keyword","type":"string","required":true,"defaultValue":"咖啡","description":"搜索关键词"}]}
```

- `set_params` 按名称合并。先核实现有参数，兼容时复用，缺失时只补所需声明；同名含义不同时先澄清。参数名使用字母、数字、下划线，且不能以数字开头。
- 流程中用 `${name}` 引用变量；参数声明处不要写 `${}`。
- 循环的 `envParam` / `idxParam` 是循环局部变量，不需要在顶层重复声明。
- 不要使用未声明的变量；`editor validate` 会报错。

例如原输入节点为 `type:5`、`text` 为“咖啡”。只把关键词改为变量时，若缺少 `keyword`，按上例保留原有的非敏感关键词作为默认值；不要把示例词带到其他流程。若没有可用值，说明试跑还需提供什么，不拿空值试跑。确认 ID 后用 `{"op":"update_step","id":"input_keyword","patch":{"text":"${keyword}"}}`。回读确认除目标值和必要的参数声明外，原有字段、入口及搜索失败到清理的连线都未改变。

### wrap_loop

`wrap_loop` 只用于重复执行。单次步骤直接连接。以下示例将三个步骤重复执行 10 次：

```json
{
  "op":"wrap_loop",
  "ids":["step_open","step_act","step_back"],
  "boxType":1,
  "name":"处理 10 条记录",
  "timesRange":["10","10"],
  "idxParam":"i"
}
```

- `wrap_loop` 按 `ids` 顺序重写 `ifOk`，清空 `ifFail`，只重定向指向首步的入边。只包装同层、沿成功边连续、单入口且单出口的线性片段。若有额外入边、分支、回跳、失败或跳过出口，保留原路径，原位修改。
- `boxType`：
  - `1`：次数循环，使用 `timesRange`
  - `2`：元素循环，使用 `condBox`
  - `3`：数据循环，使用 `content`
  - `4`：条件循环，使用 `condBox`
- `boxType` 2/3/4 需要 `envParam` 接收当前元素/行；`idxParam` 可选。
- `boxType: 3` 的 `content` 用逐行文本或 JSON 字符串数组。
- 向已有循环体内插入步骤时，`after` 指向循环体内的步骤；指向循环节点本身会插到循环外。
- 不能把已有 IF 包进新循环体。新建时先对普通步骤使用 `wrap_loop`，再在循环体内用 `add_if` 添加分支。
- 循环体内不能跳到循环外；循环结束后的 `ifOk` 由工具自动接到原后继。

## 条件格式

元素条件：

```json
{"condList":[[{"field":"resource-id","op":"EQ","value":"com.app:id/search"}]]}
```

- 外层列表是 OR，内层列表是 AND。
- 常见字段：`text`、`content-desc`、`resource-id`、`class`、`package`。
- 常见操作：`EQ`、`LIKE`、`LIKE_LEFT`、`LIKE_RIGHT`。
- 优先稳定的 resource-id。文本可能随语言、版本变化；用 `LIKE` 或候选条件时，必须确认组合后只匹配预期操作目标。
- 避免 `index` 定位；节点顺序变化时流程会漂移。

变量条件示例：

```json
{"variable":{"name":"count","op":">","value":0}}
```

可用操作：`=`、`!=`、`>`、`>=`、`<`、`<=`、`contains`、`not_contains`、`empty`、`not_empty`。变量名可带或不带 `${}`。

## 校验规则

### 回读自查

`editor validate` 不一定能识别以下写法，必须结合 `editor get` 自查：

- 对照原图检查参数、入口、成功、失败、跳过、IF 各出口、循环边界及原后继，区分本次修改和已有问题。
- `type:99` 与等待目的是否一致？等元素时检查有效条件，防止漏写后变成计时；等时间时检查时长、单位和后续状态判断。
- 定位模式是否符合现场核实的目标？用 `posType:2` 或 `posType:3` 时核对设备布局、落点或整个范围，留意录制时意外回退到坐标。
- 滑动、拖动检查 `from/to` 两端、路径和操作结果。设备布局变化时，重新核实固定或按比例换算的坐标。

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

`screen act` 仅用于授权的真机单步操作。`record:false` 不写入流程，但仍操作手机。录制另需用户明确授权；先核实 [节点适用场景](node-selection.md) 中的目标唯一性和录制范围。

- `record:true`：接到主线尾部，尾部 IF 的开放分支可能一起汇合到新步骤。未经核对不要用它修改已有分支。
- `record:{after, branch}`：插入指定分支。普通步骤用 `ok` / `fail`，IF 用从 1 开始的 case 序号或 `"else"`。
- 元素目标优先传显式条件。使用 `ref` 时先核实当前目标，注意坐标回退。`screen act swipe` 会生成坐标，按[授权录制的范围](node-selection.md#授权录制的范围)核实区域和方向，录制后回读起止位置。
- 输入 `${name}` 时确认实际默认值适合测试，不使用未经授权的敏感值。动作后重新观察，录制后回读并校验，不能只凭成功回执判断写入正确。

## 中断恢复

遇到超时、`RECORD_FAILED`、`OBSERVE_FAILED`、连接断开或用户接管时，停止发动作，不能重复点击、重发整批或重跑整图。用户接管时等用户明确交还控制再继续。恢复后重新确认会话，废弃旧引用，核对最新屏幕、业务结果和 `editor get` 回读的流程差异。

| 核实结果 | 下一步 |
| --- | --- |
| 动作已生效 | 不重做。已正确写入就只校验；若原本要求写入且确实缺步骤，只用 `editor edit` 补缺失部分，再回读、校验。 |
| 确认未生效 | 先核对流程是否部分写入并排除原因。仅在原授权仍有效、起始状态和目标均已复核时考虑重试缺失动作。 |
| 结果未知、证据冲突或无法读取 | 暂停，说明最后确认的步骤、尚缺的证据；不能把缺少录制、屏幕没变化或超时当作未执行。 |

## 真机运行、保存与交付

`editor run` 运行整图。先回读、校验，确认设备、测试数据、所有可达分支和副作用都在授权范围内。只授权搜索但后续可能提交时，不运行原图，不临时断线、删步骤或假设运行能中途停止。仅在用户另行授权的独立安全副本上重新核对会话、范围和校验结果后试跑。失败先定位实际停点与业务结果，按中断恢复处理。

仅按用户保存要求单独调用 `editor save`。用户拒绝就报告未保存，不重试；没有确认结果时标为未知。交付时分列：

- **逐步核实**：实际到达的页面、操作目标和观察到的结果，区分只观察、手动操作和工具操作。
- **已写入**：实际回读到的改动，或只读、未写入、待核实。
- **校验结果**：是否执行、错误和警告。结构通过不等于实跑成功。
- **整图试跑**：设备或副本、实际命中的分支、业务结果与失败位置；未调用 `editor run` 就写“未运行整图”。
- **未覆盖路径**：未命中的分支、未验证的状态和阻塞条件。
- **保存状态**：未请求、待确认、已保存、已拒绝或未知。
