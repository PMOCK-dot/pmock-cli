# 安装与配置

首次安装可按[快速开始](../README.md#快速开始)操作。要接入 AI 助手，请看 [MCP 接入指南](mcp.md)。

## 安装

### npm

需要 Node.js 18+，支持 macOS、Linux 和 Windows x64。

```bash
npm install -g pmock-cli@latest
```

国内镜像如果还没同步，指定官方源：

```bash
npm install -g pmock-cli@latest --registry=https://registry.npmjs.org
```

> Windows 上用 PowerShell 或 cmd 执行同一条 npm 命令；新开终端后 `where.exe pmock-cli`
> 应指向 `%APPDATA%\npm\pmock-cli.cmd`。如果提示「不是内部或外部命令」，说明 `%APPDATA%\npm`
> 不在 PATH 里，确认后重开终端；版本低于 0.1.12 请重装（那时还没有 Windows 平台包）。

### 从源码安装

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

## 本机授权

已有配置时，先检查凭据是否有效：

```bash
pmock-cli auth status
```

凭据有效且团队正确时可以直接查询，无需重新授权。

首次配置、密钥失效或切换团队时，打开本机 PMOCK 客户端，登录目标团队。在「开发者与 AI 工具」中创建或启用一组 API 密钥。

```bash
pmock-cli auth login
```

执行 `auth login` 后，核对客户端弹窗中的团队、API 地址和密钥名称，在两分钟内确认。只批准你主动发起的请求。如果已有配置，确认后会替换其中的凭据。拒绝或过期不会写入配置。授权结果不包含密钥。

授权后，检查连接并查询云手机：

```bash
pmock-cli doctor
pmock-cli phone list --format table
```

没有桌面客户端时，请在自己的终端交互执行 `pmock-cli config init`。不要将密钥发送给 AI 助手。

## 配置与环境变量

`pmock-cli auth login` 由本机客户端直接写入 `~/.pmock-cli/config.json`（Windows 为
`%USERPROFILE%\.pmock-cli\config.json`），macOS / Linux 上权限 `0600`。

配置文件包含明文凭据。同一系统用户下有读取权限的程序（包括 AI 助手）仍可读取它。不要共享该文件。若设置了覆盖凭据、配置路径或 API 地址的环境变量，`auth login` 会拒绝授权。已有配置使用其他 API 地址时请先自行检查，客户端不会自动把新密钥写入该配置。

CI、容器里用环境变量，优先级 **命令行参数 > 环境变量 > 配置文件 > 默认值**：

| 变量 | 用途 |
|---|---|
| `PMOCK_ACCESS_KEY` / `PMOCK_SECRET_KEY` | 团队凭证，必填 |
| `PMOCK_BASE_URL` | 接口地址，默认 `https://user.pmock.com/api` |
| `PMOCK_TIMEOUT` | 单次请求超时，默认 `30s` |
| `PMOCK_CLI_CONFIG` | 指向另一份配置文件，用于多团队 / 多套配置 |

Windows：PowerShell 用 `$env:PMOCK_ACCESS_KEY = "AK..."`，cmd 用 `set PMOCK_ACCESS_KEY=AK...`；
要长期保留用 `[Environment]::SetEnvironmentVariable("PMOCK_ACCESS_KEY", "AK...", "User")`。
