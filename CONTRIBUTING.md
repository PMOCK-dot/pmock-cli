# 开发与发布

本文面向维护者。用户安装和使用请见 [README.md](README.md)。

## 环境

- Go 1.25+
- Node.js 20+（仅在构建/发布 npm 包时需要）
- macOS / Linux（Windows 构建已由 CI 覆盖）

## 常用命令

```bash
make build        # 构建 bin/pmock-cli
make test         # go test -race ./...
make vet
make fmt          # gofmt 检查
make check        # fmt + vet + test
make package      # 生成 5 个平台压缩包 + checksums.txt
make npm          # 生成 npm 平台包 + wrapper
make snapshot     # GoReleaser 本地快照
```

## 目录

```text
main.go                  # go:embed openapi/*.yaml
cmd/                     # Cobra 命令树、MCP Server、doctor
internal/spec/           # OpenAPI 解析、overlay、命令/flags 生成
internal/client/         # AK/SK 签名、HTTP、重试、信封
internal/clientbridge/   # 上报 Agent 活动和数据变更、调用本地 RPA 编辑器
internal/config/         # ~/.pmock-cli/config.json
internal/output/         # 分页折叠、脱敏、json/pretty/table
internal/phonefile/      # 多段上传
internal/progress/       # 长任务进度
internal/skillgen/       # 从命令目录生成技能参考文档
openapi/                 # vendored spec + overlay.yaml
docs/                    # 安装配置、命令示例与 MCP 接入
skills/                  # Agent 技能（命令参考自动生成，通用和脚本指南手写）
scripts/                 # install / package / build-npm / publish-npm
Formula/                 # Homebrew formula
```

## spec 驱动

`openapi/pmock-openapi.yaml` 是唯一事实源，`openapi/overlay.yaml` 提供：

- 用户可见命令路径、别名
- 风险等级：`read` / `write` / `costly` / `destructive`
- 异步策略：`phone` / `action` / `rpa`
- 请求体默认值，例如截图 `isRemove: true`
- 示例、内部命令隐藏

新增或修改接口：

1. 更新 `openapi/pmock-openapi.yaml`（`./scripts/update-spec.sh`）；
2. 在 `overlay.yaml` 增加/调整映射；
3. 运行 `go test ./internal/spec`；
4. 如有必要补充 `cmd` 或 `internal` 的测试。

`internal/spec/catalog_test.go` 会强制 60 个 operation 与 overlay 一一对应，
漏项或重复都会失败。

## 测试

```bash
go test -race -count=1 ./...
```

覆盖：

- `auth`：签名固定向量
- `client`：httptest 校验签名头、查询编码、重试、业务错误、分页响应
- `spec`：60 个 operation / overlay 覆盖 / 关键命令 flag
- `cmd`：请求组装、`--json`、必填校验、`--wait`、MCP 工具/参数
- `phonefile`：MD5、分片、MinIO/OBS mergeList、断点续传
- `output`：分页折叠、脱敏、JSON 转义、表格、中文宽度

真实 API 冒烟需要对应环境的 AK/SK，建议只读：

```bash
export PMOCK_BASE_URL=https://user.ts.pmock.cn/api
export PMOCK_ACCESS_KEY=...
export PMOCK_SECRET_KEY=...
pmock-cli doctor
pmock-cli phone list --page-size 1
```

## MCP

`cmd/mcp.go` 把 `spec.Catalog` 映射为 12 个分组 tool，每个 action 通过
in-process CLI 执行。新增 action 时不需要另写一套 API 客户端，只要保证
命令在 catalog 中可见。

MCP SDK 把工具参数解码进 `map[string]any`，JSON 数字一律变成 `float64`。
手机、任务等 64 位 ID 超过 2^53 后会在这一步丢精度，所以约定调用方用
字符串传 ID（`"id": "1900000000000000123"`）；`formatMCPParam` 对 ≥2^53 的
数字直接报错，避免把四舍五入后的 ID 发给 API。改参数处理时请保留该保护，
并覆盖 `TestBuildCLIArgsLargeIDs`。

## 发布

### 一条命令发版

```bash
./scripts/release.sh             # 自动推断版本并发布
./scripts/release.sh 0.1.17      # 指定版本（v 可省略）
./scripts/release.sh --dry-run   # 只打印计划，不动仓库
```

版本推断规则：`feat:` → minor，`feat!:` / `BREAKING CHANGE` → major，其余 → patch。

脚本依次做四件事：

1. 校验工作区干净、在 `main` 且没有落后 `origin/main`；
2. 打 annotated tag `vX.Y.Z`，推 `main` 和 tag，触发 `release.yml`；
3. 轮询 Release，等 `checksums.txt` 出现（默认最多 15 分钟）；
4. 回填 `Formula/pmock-cli.rb` 的 `version`、4 个 `sha256` 和 `brew test` 断言，
   提交 `release: vX.Y.Z formula and checksums` 并推回 `main`。

发布失败或只想补 formula（脚本幂等，已是最新则不提交）：

```bash
./scripts/release.sh --formula-only 0.1.17
```

也可以走 Makefile：`make release RELEASE_VERSION=0.1.17`。不想动 formula 时加
`--skip-formula`；CI 慢可以先发版，之后再 `--formula-only` 补。

推送 `v*` tag 后，`release.yml` 在构建前检查 tag 指向的提交是否已包含在
`origin/main` 的历史中。未合入时，GitHub Release 和 npm 发布都会被阻止。
允许 `main` 在打 tag 后继续前进，例如提交 Homebrew 配方。

1. `goreleaser` — 生成 GitHub Release：

   - darwin/arm64、darwin/amd64
   - linux/amd64、linux/arm64
   - windows/amd64
   - `checksums.txt`

2. `npm-preflight` 与 `goreleaser` 并行检查 `NPM_TOKEN` 是否已配置。
3. `publish-npm` 在 `goreleaser` 成功且 `NPM_TOKEN` 已配置时构建并发布 npm 包。

`publish-npm` 放在 `release.yml` 而不是依赖 `npm.yml` 的 `release: published`：
GoReleaser 用 `GITHUB_TOKEN` 创建 Release，而 GitHub 不会为这类 token 触发的事件
启动其他 workflow，所以那个触发器从来没生效过。

### 单独重发 npm

发布失败或需要补平台时，重跑即可（脚本幂等，已存在的版本跳过）：

```bash
VERSION=0.1.6 make npm
VERSION=0.1.6 ./scripts/publish-npm.sh
```

也可以手动跑 `npm.yml`（workflow_dispatch，输入不带 `v` 的版本号），或在 GitHub 上
手动发布 draft Release 触发它。两种方式都从对应的 tag 构建，并在构建前检查提交
是否已合入 `origin/main`。手动输入的版本必须有对应的 `vX.Y.Z` tag。

单个平台失败不会阻塞 wrapper，但如果所有平台包都没
发出去，脚本会拒绝发布 wrapper（否则 `latest` 会指向一个装不起来的 CLI）。

Windows 的 npm 平台包名是 `pmock-cli-windows-x64`：`pmock-cli-win32-x64` 这个
变体名会被 npm 的 spam 检测拦截（`Package name triggered spam detection`），
尽管 `os` 字段仍然写 `win32`。

### Homebrew

`Formula/pmock-cli.rb` 使用 Release 的 checksum。发布新版本后同步更新
version 和 4 个 sha256。

## 代码约定

- Go 代码通过 `gofmt`，提交前跑 `make check`
- 新增用户可见文案保持中文；命令/flag 使用英文
- Agent 技能（`skills/`）：frontmatter 的 `description` 用英文，以 `PMOCK ` 开头、包含 `Use when ...`；
  正文和标题用中文；命令、flag、JSON 字段名不翻译（`go test ./internal/skillgen` 会校验这一点）
- 不在日志、错误、测试快照里输出真实 AK/SK
- 修改输出层时确认脱敏字段仍然生效（`password`、`adbPassword`、`accessKey`、`token`）
- 破坏性命令必须在 overlay 标 `destructive`，并在需要时要求 `--yes`
