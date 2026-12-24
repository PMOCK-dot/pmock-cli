# 接入 AI 助手

通过 [MCP](https://modelcontextprotocol.io/)，AI 助手可以调用 `pmock-cli` 管理云手机、应用、网络和云端任务，也可以连接[本地 RPA 编辑器](#编写-rpa-流程)。

## 安装与授权

请先按[快速开始](../README.md#快速开始)安装 CLI。由 AI 助手代为安装时，先说明要修改的文件；若已安装其他版本，切换前征得用户同意。

运行 `pmock-cli auth status`。凭据有效时，请用户确认是否沿用当前团队。首次配置、凭据失效或切换团队时，请用户在本机 PMOCK 客户端登录目标团队，再执行 `pmock-cli auth login`，等待用户在客户端确认。拒绝、超时或失败时停止。

不要向用户索取密钥、读取凭据文件，或将密钥放入 MCP 配置、命令参数或对话中。更多配置见[本机授权](setup.md#本机授权)。

## 配置 MCP

将下面的 `pmock` 条目合并到 AI 客户端的 `mcpServers` 中，保留其他服务。配置文件示例：Trae 的 `~/.trae/mcp/mcp.json`、Cursor 的 `~/.cursor/mcp.json`。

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

## 验证接入

运行 `pmock-cli doctor`，检查 `data.ok` 和 `api` 检查项。重新加载 MCP 服务，在 AI 客户端调用 `tools/list`，确认可以看到 `pmock_*` 工具。

工具和每个动作要的参数字段，用 `pmock_help` / `pmock_docs` 查；CLI 侧对应 `pmock-cli docs <command>`。

## 安装 Skills（可选）

安装与 npm 最新版 CLI 对应的全部技能：

```bash
npx skills@latest add "https://github.com/PMOCK-dot/pmock-cli/tree/v$(npm view pmock-cli@latest version)/skills" -g --all -y
```

编写或修改流程用 [pmock-rpa-scripting](../skills/pmock-rpa-scripting/SKILL.md)，管理云端模板和定时任务用 [pmock-rpa](../skills/pmock-rpa/SKILL.md)。只安装脚本编写指南：

```bash
npx skills@latest add "https://github.com/PMOCK-dot/pmock-cli/tree/v$(npm view pmock-cli@latest version)/skills" --skill pmock-rpa-scripting -g -y
```

只配置了 MCP 时，可通过 `pmock_docs` 传 `{"command":"pmock-rpa-scripting"}` 阅读内置指南。追加主题名可读参考页，例如 `{"command":"pmock-rpa-scripting node-selection"}`。另一个主题为 `flow-protocol`。

## 编写 RPA 流程

使用配套版本的 PMOCK 桌面端，打开流程，在编辑器「更多 → AI 协作」中开启「允许 AI 操作」。沿用已有的 `pmock-cli mcp` 配置。管理云端模板和定时任务请看 [RPA 任务命令](commands.md#rpa)。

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

新建流程或调整业务规则时，AI 会先和用户[确认业务流程](../skills/pmock-rpa-scripting/SKILL.md#先和用户确认业务流程)。简单业务用一行「输入 → 操作 → 预期结果」确认即可；复杂业务则结合实际案例画流程图，核对判断条件、异常处理和人工接手点。仅梳理业务无需连接手机。

新增或修改页面交互时，先在目标手机上 `screen observe` 核对元素，在授权范围内用 `screen act` 单步操作，再次观察确认结果后才写入。未进入的页面不猜写。`record:false` 仍会操作手机；已授权录制的步骤无需重复添加。

向 `pmock_rpa_editor` 传 `{"action":"edit","describe":true}` 可查看参数。`edit` 通过 `params.ops` 直接修改 `params.sessionId` 指定的当前流程。每批写入后用 `get` 回读，再用 `validate` 检查结构。结构校验不代表整图运行成功。`save` 需在编辑器确认。执行超时先检查流程和设备状态，避免重复操作。

## 与 PMOCK 客户端联动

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
