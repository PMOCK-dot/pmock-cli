# pmock-cli

![Release](https://github.com/PMOCK-dot/pmock-cli/actions/workflows/release.yml/badge.svg)
![npm](https://img.shields.io/npm/v/pmock-cli.svg)
![Go](https://img.shields.io/badge/go-%3E%3D1.25-blue.svg)
![License: Apache-2.0](https://img.shields.io/badge/License-Apache_2.0-blue.svg)

用 `pmock-cli` 在终端或脚本里管理 PMOCK 云手机、应用、文件、网络和 RPA 任务。也可以[通过 MCP 接入 AI 助手](docs/mcp.md)。

## 快速开始

使用 Node.js 18+，支持 macOS、Linux 和 Windows x64。

```bash
npm install -g pmock-cli@latest
```

首次使用，打开本机 PMOCK 客户端，登录目标团队，在「开发者与 AI 工具」中创建或启用 API 密钥。运行以下命令，在客户端核对团队并确认授权：

```bash
pmock-cli auth login
```

授权后，查询团队的云手机：

```bash
pmock-cli phone list --format table
```

已有配置可用 `pmock-cli auth status` 检查。没有桌面客户端时，可在自己的终端运行 `pmock-cli config init`。详见[安装、授权与环境变量](docs/setup.md)。

## 常用命令

```bash
pmock-cli phone list --name-or-code demo   # 按名称或编号查找手机
pmock-cli app list --page-size 10         # 查看应用
pmock-cli rpa task list                   # 查看云端 RPA 任务
pmock-cli docs phone start                # 查看开机参数和示例
```

默认输出 JSON，终端查看时可加 `--format table`。用 `pmock-cli --help` 查看全部命令。

## 使用指南

| 想做什么 | 查看文档 |
| --- | --- |
| 从源码安装、排查授权问题、配置 CI | [安装与配置](docs/setup.md) |
| 操作手机、上传文件、管理应用、代理和账单 | [命令示例](docs/commands.md) |
| 在脚本里处理分页、失败和退出码 | [输出格式](docs/commands.md#输出) |
| 让 AI 助手管理云手机 | [配置 MCP 和 Skills](docs/mcp.md) |
| 在桌面端和 AI 一起编写或调试流程 | [本地 RPA 编辑器](docs/mcp.md#编写-rpa-流程) |
| 管理云端 RPA 模板和定时任务 | [RPA 任务命令](docs/commands.md#rpa) |

[开放 API 文档](https://help.pmock.com/zh/api-docs/api-docs.html) · [版本发布](https://github.com/PMOCK-dot/pmock-cli/releases) · [问题反馈](https://github.com/PMOCK-dot/pmock-cli/issues) · [参与开发](CONTRIBUTING.md) · [Apache-2.0](LICENSE)
