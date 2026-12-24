# pmock-cli

![Release](https://github.com/PMOCK-dot/pmock-cli/actions/workflows/release.yml/badge.svg)
![npm](https://img.shields.io/npm/v/pmock-cli.svg)
![Go](https://img.shields.io/badge/go-%3E%3D1.25-blue.svg)
![License: Apache-2.0](https://img.shields.io/badge/License-Apache_2.0-blue.svg)

PMOCK 开放 API 的命令行客户端。用团队的 **Access Key / Secret Key** 直接管理云手机、
应用、文件、网络和 RPA 任务，不需要打开客户端，也不需要本机登录态。

## 为什么选择 pmock-cli？

- **全 API 覆盖** — 云手机、UI 自动化、文件、应用、代理、RPA、商品、团队、钱包账单
- **单一二进制，零依赖** — Windows / macOS / Linux 同一个可执行文件，AK/SK 直连
- **对脚本与 Agent 友好** — 默认 JSON，`--format table` 给人看， `--json` 覆盖自动化
- **开源** — Apache-2.0，命令、文档、Agent 技能出自同一份 OpenAPI 目录

## 功能概览

| 类别 | 能力 |
|---|---|
| 📱 云手机 | 列表、创建、启停、重启、重置、续费、截图、GPS、分组、标签、改名、转让 |
| 👆 UI 自动化 | 点击、双击、长按、滑动、拖动、输入、应用操作 |
| 📁 文件 | 扫描、上传（自动分片 + MD5）、下载 |
| 🧩 应用 | 列表、安装、升级、启停、团队应用库 |
| 🌐 网络 | 代理与代理组、连通性检测 |
| 🤖 RPA | 模板、定时任务、本地编辑器与手机观察 |
| 💰 账单 | 钱包余额、充值套餐、消费 / 充值流水 |
| 🏢 平台 | 商品与 SKU、品牌、标签、团队成员与授权 |

---

## 安装与快速开始

### 环境要求

- **npm 方式**：Node.js 18+，Windows（x64）、macOS、Linux 通用
- **源码方式**：Go 1.25+

### 快速开始（人类用户）

#### 安装

**方式一 — 从 npm 安装（推荐，Windows / macOS / Linux 通用）：**

```bash
npm install -g pmock-cli@latest
```

国内镜像如果还没同步，指定官方源：

```bash
npm install -g pmock-cli@latest --registry=https://registry.npmjs.org
```

**方式二 — 从源码安装：**

需要 Go 1.25+。

```bash
git clone https://github.com/PMOCK-dot/pmock-cli.git
cd pmock-cli
sudo make install     # 装到 /usr/local/bin；不想用 sudo 就 PREFIX=$HOME/.local make install
```

不想 clone 的话也可以直接：

```bash
go install github.com/PMOCK-dot/pmock-cli@latest
```

产物在 `$(go env GOPATH)/bin/pmock-cli`。

验证安装：

```bash
pmock-cli version
```

> Windows 上用 PowerShell 或 cmd 执行同一条 npm 命令；新开终端后 `where.exe pmock-cli`
> 应指向 `%APPDATA%\npm\pmock-cli.cmd`。如果提示「不是内部或外部命令」，说明 `%APPDATA%\npm`
> 不在 PATH 里，确认后重开终端；版本低于 0.1.12 请重装（那时还没有 Windows 平台包）。

#### 配置与使用

在同一台电脑上打开支持授权的 PMOCK 客户端，登录目标团队。在「开发者与 AI 工具」中创建或启用一组 API 密钥。

```bash
pmock-cli auth status    # 检查现有凭据是否可用
pmock-cli auth login     # 首次配置、密钥失效或切换团队时执行
pmock-cli doctor         # 验证配置和连通性
pmock-cli phone list --format table
```

执行 `auth login` 后，核对客户端弹窗中的团队、API 地址和密钥名称，在两分钟内确认。只批准你主动发起的请求。如果已有配置，确认后会替换其中的凭据。拒绝或过期不会写入配置。授权结果不包含密钥。

### 快速开始（AI Agent）

**第一步 — 安装 CLI**

先说明将修改的文件。若已安装其他版本，切换前征得用户同意。

```bash
npm install -g pmock-cli@latest
```

**第二步 — 配置 MCP 并请求本机授权**

按下方 [MCP 配置](#mcpai-agent-接入) 合并 stdio 服务，保留其他条目。执行 `pmock-cli auth status`。如果现有凭据可用，请用户确认是否沿用，验证通过无法证明当前团队一致。首次配置、凭据失效或切换团队时，请用户在本机 PMOCK 登录目标团队，执行 `pmock-cli auth login` 并等待用户在客户端确认。拒绝、超时或失败时停止。不要向用户索取密钥、读取凭据文件或将密钥放入 MCP 配置、命令参数或对话中。

**第三步 — 验证接入**

运行 `pmock-cli doctor`，检查 `data.ok` 和 `api` 检查项。重新加载 MCP 服务，在 AI 客户端调用 `tools/list`，确认可以看到 `pmock_*` 工具。

**第四步 — 安装 Skills（可选）**

把技能包装进 Agent，让它知道什么时候该调哪条命令：

```bash
npx skills@latest add "https://github.com/PMOCK-dot/pmock-cli/tree/v$(npm view pmock-cli@latest version)/skills" -g --all -y
```

编写或修改流程用 [pmock-rpa-scripting](skills/pmock-rpa-scripting/SKILL.md)，管理云端模板和定时任务用 [pmock-rpa](skills/pmock-rpa/SKILL.md)。只安装脚本编写指南：

```bash
npx skills@latest add "https://github.com/PMOCK-dot/pmock-cli/tree/v$(npm view pmock-cli@latest version)/skills" --skill pmock-rpa-scripting -g -y
```

只配置了 MCP 时，可通过 `pmock_docs` 传 `{"command":"pmock-rpa-scripting"}` 阅读内置指南。追加主题名可读参考页，例如 `{"command":"pmock-rpa-scripting node-selection"}`。另一个主题为 `flow-protocol`。

---

## 配置与环境变量

`pmock-cli auth login` 由本机客户端直接写入 `~/.pmock-cli/config.json`（Windows 为
`%USERPROFILE%\.pmock-cli\config.json`），macOS / Linux 上权限 `0600`。

配置文件包含明文凭据。同一系统用户下有读取权限的程序（包括 AI 助手）仍可读取它。不要共享该文件。若设置了覆盖凭据、配置路径或 API 地址的环境变量，`auth login` 会拒绝授权。已有配置使用其他 API 地址时请先自行检查，客户端不会自动把新密钥写入该配置。没有桌面客户端时，用户仍可在自己的终端交互执行 `pmock-cli config init`。

CI、容器里用环境变量，优先级 **命令行参数 > 环境变量 > 配置文件 > 默认值**：

| 变量 | 用途 |
|---|---|
| `PMOCK_ACCESS_KEY` / `PMOCK_SECRET_KEY` | 团队凭证，必填 |
| `PMOCK_BASE_URL` | 接口地址，默认 `https://user.pmock.com/api` |
| `PMOCK_TIMEOUT` | 单次请求超时，默认 `30s` |
| `PMOCK_CLI_CONFIG` | 指向另一份配置文件，用于多团队 / 多套配置 |

Windows：PowerShell 用 `$env:PMOCK_ACCESS_KEY = "AK..."`，cmd 用 `set PMOCK_ACCESS_KEY=AK...`；
要长期保留用 `[Environment]::SetEnvironmentVariable("PMOCK_ACCESS_KEY", "AK...", "User")`。

---

## 常用命令

| 命令组 | 用途 |
|---|---|
| `phone` | 云手机列表、创建、启停、重启、重置、续费、截图、GPS |
| `phone action` | 点击、双击、长按、滑动、拖动、输入、应用操作 |
| `phone file` | 文件扫描、下载、上传 |
| `app` | 应用列表、安装、升级、启停 |
| `network` | 代理与网络检测 |
| `rpa` | RPA 模板、任务、本地流程编辑与观察 |
| `product` | 商品、SKU、价格 |
| `team` | 团队成员 |
| `auth` / `config` | 鉴权与配置 |
| `doctor` | 诊断 |
| `mcp` | MCP Server |

### 云手机

```bash
# 列表
pmock-cli phone list --page-size 100
pmock-cli phone list --name-or-code demo
pmock-cli phone list --status 1
pmock-cli phone list --group-id 123

# 开关机 / 重启
pmock-cli phone start --id 123 --wait
pmock-cli phone stop --id 123 --wait
pmock-cli phone restart --id 123 --wait

# 截图（默认删除手机中的截图文件）
pmock-cli phone screen --id 123
pmock-cli phone screen --id 123 --is-remove=false

# 需要花钱或不可逆的操作
pmock-cli phone create --spu-id 1 --sku-id 2 --num 1
pmock-cli phone remove --id 123 --yes
```

### UI 自动化

动作类命令使用 **code**，不是 id：

```bash
pmock-cli phone action click --code A1 --pos-type 2 --pos 100,200 --wait
pmock-cli phone action input --code A1 --text "hello" --wait
pmock-cli phone action swipe --code A1 --pos1 100,200 --pos2 100,600
```

### 文件上传

```bash
pmock-cli phone file upload --id 123 --file ./video.mp4
pmock-cli phone file upload --id 123 --file ./app.apk --type app
```

- 自动计算 MD5
- 自动分片上传
- 默认推送到 `/sdcard/Download`
- `--dest` 可指定手机目录
- `--type app` 返回的 `envFileId` 可传给 `app install --file-id`

### 应用

```bash
pmock-cli app list --page-size 10 --apk-name tiktok
pmock-cli app install --id 123 --file-id 456 --apk-pkg com.example.app \
  --apk-name Example --apk-version-name 1.0 --apk-version-code 1
```

### RPA

```bash
pmock-cli rpa template list
pmock-cli rpa task list
pmock-cli rpa task add --template-id 9 --name daily --json @task.json --wait
```

### 分组、标签与改名

```bash
pmock-cli phone group list
pmock-cli phone group create --name 投放A
pmock-cli phone move-group --id 7 --phone-ids 1,2        # -1 表示移出分组

pmock-cli tag list
pmock-cli tag create --tag-name tiktok --color '#ff0000'
pmock-cli phone update-tags --phone-id 123 --mode append --tag-ids 1,2
pmock-cli phone batch-update-tags --phone-ids 1,2,3 --mode replace --tag-ids 4

pmock-cli phone update-name --id 123 --name demo-01
pmock-cli phone batch-update-remark --phone-ids 1,2 --mode update --remark "第一批"
```

标签的 `--mode` 取 `append`（追加）/ `replace`（替换）/ `clear`（清空）；备注的 `--mode` 取 `update` / `clear`。

### 代理

```bash
pmock-cli network list
pmock-cli network add --json '[{"scheme":"socks5","server":"1.2.3.4","port":1080}]'
pmock-cli network check --network-id 5
pmock-cli network group list
```

### 钱包与账单

```bash
pmock-cli user balance              # 查余额
pmock-cli order consume-record      # 消费流水
pmock-cli order recharge-record     # 充值流水
pmock-cli payment recharge-config   # 可充值套餐
pmock-cli payment recharge --team-id 1 --method wallet_pay \
  --recharge-type fixed --recharge-id 9      # 真实扣款，属 costly
```

### 转让手机（三步）

```bash
pmock-cli phone transfer send-code --phone-ids 1,2 --transfer-options 7 \
  --target-boss-email boss@team.com --target-team-name 新团队
pmock-cli phone transfer confirm --phone-ids 1,2 --transfer-options 7 \
  --verification-code 123456 --yes                                      # 不可逆
pmock-cli phone transfer cancel --phone-ids 1,2
```

更多命令：

```bash
pmock-cli --help
pmock-cli phone --help
pmock-cli docs phone start              # 纯文本参数说明
pmock-cli docs phone list --markdown    # Agent reference 页（示例 + 响应字段）
pmock-cli commands
```

---

## 输出

默认输出 JSON：

```json
{
  "traceId": "...",
  "code": 200,
  "msg": "查询成功",
  "data": {}
}
```

- `code` 为 `0` 或 `200` 表示成功
- 其他 code 表示失败，`msg` 是原因
- 分页接口统一输出为 `data.total` + `data.rows`

```json
{
  "data": {
    "total": 6,
    "rows": [ ... ]
  }
}
```

- `password`、`adbPassword`、`accessKey`、`token` 等字段会自动替换为 `****`

格式：

```bash
pmock-cli phone list --format json
pmock-cli phone list --format pretty
pmock-cli phone list --format table
```

退出码：

| 码 | 含义 |
|---|---|
| 0 | 成功 |
| 1 | 业务失败 |
| 2 | 参数 / 配置错误 |
| 3 | 网络、超时、鉴权失败 |

`--allow-business-error` 可以让业务失败也返回 0，适合只判断接口可达性的脚本。

---

## MCP（AI Agent 接入）

`pmock-cli` 可以作为 [MCP](https://modelcontextprotocol.io/) 服务器运行，把全部 CLI 能力
（云手机、UI 自动化、文件、应用、网络、RPA、商品、团队、账单）以 MCP 工具的形式暴露。

在 MCP 客户端配置里加入下面这段（Trae 的 `~/.trae/mcp/mcp.json`、Cursor 的 `~/.cursor/mcp.json`，
或 `claude mcp add`）：

```json
{
  "mcpServers": {
    "pmock": {
      "command": "pmock-cli",
      "args": ["mcp"]
    }
  }
}
```

CLI 和 MCP 共享 `pmock-cli auth login` 授权的本机配置。请勿设置密钥环境变量覆盖授权。如果 Windows 上的 MCP 客户端无法直接启动 `.cmd`，可把 `command` 换成 `cmd`、`args` 换成 `["/c", "pmock-cli", "mcp"]`，或直接指向已安装的 `pmock-cli.exe`。

工具和每个动作要的参数字段，用 `pmock_help` / `pmock_docs` 查；CLI 侧对应 `pmock-cli docs <command>`。

### 与 PMOCK 客户端联动

`pmock-cli`（包括 `pmock-cli mcp` 和 AI 直接执行的 CLI 命令）发起手机操作、或写命令成功后，
如果本机 PMOCK 客户端正在运行，会把事件上报给客户端：

- 云手机列表出现 `AI` 角标，右下角显示「Agent 正在操作 <手机名> · 截图/点击/开机…」
- 同一台手机 5 分钟内首次被操作时自动打开远程桌面窗口（不抢焦点）
- 写操作完成后客户端列表/分组/标签自动刷新

开机 / 重启 / 重置是例外：它们要等接口受理成功后才上报活动，否则客户端会在请求发出前就打开
远程窗口，画面停在「已关机」。其余手机操作仍在发起时上报，保证长任务一开始就有角标。

不需要额外配置：客户端会在 `userData/mcp/runtime.json` 写入端口和 token，CLI 自动发现并携带
Bearer token 上报。客户端没启动、端口/token 过期或请求超时都会静默跳过，不影响工具调用。

| 变量 | 作用 |
|---|---|
| `PMOCK_CLIENT_LINK=0` | 关闭联动 |
| `PMOCK_CLIENT_RUNTIME` | 指定 `runtime.json`（或所在目录），用于非默认安装位置 |

需要客户端包含 `POST /agent-event` 端点；没有该端点的旧客户端会自动 404，CLI 忽略。

### RPA 编辑器与手机观察（本地）

使用配套版本的 PMOCK 桌面端，打开流程，在编辑器「更多 → AI 协作」中开启「允许 AI 操作」。沿用已有的 `pmock-cli mcp` 配置。模板、任务和进度查询依旧使用开放 API。

```bash
pmock-cli rpa editor sessions
pmock-cli rpa editor info --session-id e7
pmock-cli rpa editor get --session-id e7
pmock-cli rpa screen observe --session-id e7 --json '{"image":true}'
pmock-cli rpa editor edit --describe
pmock-cli rpa editor validate --session-id e7
```

将 `e7` 换成实际会话 ID。只有一个协作窗口时可省略 `--session-id`。命令输出为 JSON，`content` 包含文本和可选的 Base64 图片。`PMOCK_CLIENT_LINK=0` 会禁用本地调用。

| MCP 工具 | action |
| --- | --- |
| `pmock_rpa_editor` | `sessions`、`info`、`get`、`edit`、`validate`、`run`、`save` |
| `pmock_rpa_screen` | `observe`、`act` |

新建流程或调整业务规则时，AI 会先和用户[确认业务流程](skills/pmock-rpa-scripting/SKILL.md#先和用户确认业务流程)。简单业务用一行「输入 → 操作 → 预期结果」确认即可；复杂业务则结合实际案例画流程图，核对判断条件、异常处理和人工接手点。仅梳理业务无需连接手机。

新增或修改页面交互时，先在目标手机上 `screen observe` 核对元素，在授权范围内用 `screen act` 单步操作，再次观察确认结果后才写入。未进入的页面不猜写。`record:false` 仍会操作手机；已授权录制的步骤无需重复添加。

向 `pmock_rpa_editor` 传 `{"action":"edit","describe":true}` 可查看参数。`edit` 通过 `params.ops` 直接修改 `params.sessionId` 指定的当前流程。每批写入后用 `get` 回读，再用 `validate` 检查结构。结构校验不代表整图运行成功。`save` 需在编辑器确认。执行超时先检查流程和设备状态，避免重复操作。

## 项目结构

```text
cmd/            命令定义（cobra），每个命令组一个文件
internal/
  client/       HTTP 客户端、请求签名、响应信封
  clientbridge/ 向本机 PMOCK 客户端上报活动、调用 RPA 编辑器
  config/       配置文件与环境变量解析
  output/       JSON / pretty / table 三种渲染
  progress/     长任务进度状态归一
  skillgen/     由命令目录生成 skills/ 与 docs/
  spec/         OpenAPI 目录解析
  auth/ build/ exitcode/ phonefile/
openapi/        pmock-openapi.yaml + overlay.yaml（命令的唯一事实来源）
skills/         给外部 Agent 的技能包（命令文档自动生成，通用和脚本指南手写）
scripts/        install.sh、打包与 npm 发布
Formula/        Homebrew formula
```

---

## 链接

- 开放 API 文档：https://help.pmock.com/zh/api-docs/api-docs.html
- Releases：https://github.com/PMOCK-dot/pmock-cli/releases
- 问题反馈：https://github.com/PMOCK-dot/pmock-cli/issues

参与开发请见 [CONTRIBUTING.md](CONTRIBUTING.md)。

---

Apache-2.0，见 [LICENSE](LICENSE)。
