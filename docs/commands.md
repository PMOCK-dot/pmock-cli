# 命令示例与输出

先完成[安装与授权](setup.md)。示例中的手机 ID、编号、团队和文件路径都需要换成实际值。每次只执行需要的命令。

## 查找命令

```bash
pmock-cli --help
pmock-cli phone --help
pmock-cli docs phone start              # 纯文本参数说明
pmock-cli docs phone list --markdown    # Agent reference 页（示例 + 响应字段）
pmock-cli commands
```

| 命令组 | 用途 |
|---|---|
| `phone` | 云手机列表、创建、启停、重启、重置、续费、截图、GPS |
| `phone action` | 点击、双击、长按、滑动、拖动、输入、应用操作 |
| `phone file` | 文件扫描、下载、上传 |
| `app` | 应用列表、安装、升级、启停 |
| `network` | 代理与网络检测 |
| `rpa` | RPA 模板、任务、本地流程编辑与观察 |
| `tag` | 标签 |
| `user` / `order` / `payment` | 余额、账单和充值 |
| `product` | 商品、SKU、价格 |
| `team` | 团队成员 |
| `auth` / `config` | 鉴权与配置 |
| `doctor` | 诊断 |
| `mcp` | MCP Server |

## 常用命令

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
```

创建手机可能产生费用，删除手机不可撤销。请先核对套餐、数量或目标手机。

```bash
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

以下命令用于云端模板和任务。要和 AI 一起编写或调试本地流程，请看[本地 RPA 编辑器](mcp.md#编写-rpa-流程)。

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
```

以下示例会真实扣款，先确认团队、支付方式和套餐。

```bash
pmock-cli payment recharge --team-id 1 --method wallet_pay \
  --recharge-type fixed --recharge-id 9
```

### 转让手机

先发送验证码，再选择确认或取消。确认转让不可撤销。

```bash
pmock-cli phone transfer send-code --phone-ids 1,2 --transfer-options 7 \
  --target-boss-email boss@team.com --target-team-name 新团队
```

确认转让：

```bash
pmock-cli phone transfer confirm --phone-ids 1,2 --transfer-options 7 \
  --verification-code 123456 --yes
```

如果尚未确认，可取消转让：

```bash
pmock-cli phone transfer cancel --phone-ids 1,2
```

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
    "total": 0,
    "rows": []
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
