# openqq-zreobot

基于 Go 和 ZeroBot 的 QQ 机器人，通过 OneBot v11 正向 WebSocket 连接已部署的 OpenQQ。在已授权的私聊或群聊中发送 `/ping`，机器人会在当前会话回复 `pong`。

## 本地开发

使用 go.mod 指定的 Go 版本，在仓库根目录复制开发配置，填写 OpenQQ 的 WebSocket 地址和 OneBot Access Token 后启动。

```bash
cp -n config/config.yaml.example config/config.yaml
go run ./cmd/bot
```

在 `config/config.yaml` 中填写允许响应的群号和私聊 QQ 号。

```yaml
access:
  allowed_group_ids: [123456789, 987654321]
  allowed_private_ids: [100000001, 100000002]
```

Compose 部署时，对应设置 `ALLOWED_GROUP_IDS=123456789,987654321` 和 `ALLOWED_PRIVATE_IDS=100000001,100000002`。两份名单独立生效，留空会关闭对应入口。号码必须是正整数，格式错误会导致启动失败。

管理员可发送 `/ping-admin` 验证权限，成功时机器人回复 `pong`。

`/ping` 向名单内的群成员和私聊用户开放，白名单私聊用户也可执行 `/ping-admin`。在白名单群内，机器人按 OneBot v11 的 `sender.role` 识别群主和管理员。事件缺少角色时，通过 `get_group_member_info` 查询群成员身份。名单外的群和私聊均静默忽略。

在白名单群或私聊中发送 `/help` 查看普通指令。白名单私聊用户、群主和群管理员可发送 `/help-admin` 查看管理指令。

请从消息开头发送指令，例如 `/tps`。夹在正文中或放在引用、提及之后的命令不会触发。

## 群聊文字和图片问答

在 Letta 中为每个启用 AI 的群创建专用 Agent。JSON 模板中有对话模型、提示词和本服资料。

### 填写 Agent 配置

从 `config/letta-agent.json.example` 复制一份 `config/letta-agent.json`。填写 `server_info` 的 `value`，JSON 字符串用 `\n` 换行。服务器资料由管理员维护，Agent 可以读取。

文字和图片共用 Agent 的 GPT-6 Luna。Letta 0.16.8 通过 `llm_config` 指定这个模型。该版本用 Chat Completions 调用 GPT-6 Luna，模板的工具列表为空。将来使用支持 GPT-6 函数调用的 Letta 版本时，可以挂载 `conversation_search` 和 `archival_memory_search` 恢复检索。

新建群 Agent 时，填写 `name` 后可以把这份 JSON 直接提交给 Letta。

```bash
curl --fail-with-body --json @config/letta-agent.json http://127.0.0.1:8283/v1/agents/
```

应用到已有群 Agent 时，使用原 `letta_agent_id` 更新模型和提示词，再同步记忆块和工具，以保留已有对话。 [Letta 更新 Agent](https://docs.letta.com/api/typescript/resources/agents/methods/update) · [Letta 记忆块](https://docs.letta.com/v1-sdk/memory/memory-blocks) · [Letta 挂载工具](https://docs.letta.com/api/typescript/resources/agents/subresources/tools/methods/attach)

### 将 QQ 群绑定到 Agent

将启用 AI 的群加入 `access.allowed_group_ids`，再在 `ai.groups` 中填写群号和 Agent ID。Letta 地址由各群共用。

```yaml
access:
  allowed_group_ids: [123456789, 987654321]
ai:
  letta_base_url: "http://127.0.0.1:8283"
  groups:
    "123456789": "agent-123e4567-e89b-42d3-8456-426614174000"
    "987654321": "agent-223e4567-e89b-42d3-8456-426614174001"
```

Compose 部署时，在同一份环境文件中填写 `ALLOWED_GROUP_IDS`、`LETTA_BASE_URL` 和 `AI_GROUP_AGENTS`。群映射使用单行 JSON。

```dotenv
ALLOWED_GROUP_IDS=123456789,987654321
LETTA_BASE_URL=http://127.0.0.1:8283
AI_GROUP_AGENTS='{"123456789":"agent-123e4567-e89b-42d3-8456-426614174000","987654321":"agent-223e4567-e89b-42d3-8456-426614174001"}'
```

旧的 `ai.group_id` 和 `ai.letta_agent_id` 或 `AI_GROUP_ID` 和 `LETTA_AGENT_ID` 仍可使用，也可以与新映射合并。同一个群的两处绑定须一致，每个 Agent 只绑定一个群。各群分别保存对话和 Redis 上下文，也能同时提问。

启动后在测试群发送 `@机器人 新手第一天要准备什么？`。识图时，在同一条消息里发 `@机器人`、一张图片和问题，例如“这张图里从左到右是什么颜色？”。也可以只提及机器人并附图，机器人会描述图片。图片由 OpenQQ 的 `get_image` 提供，支持不超过 16 MiB 的 PNG、JPEG 和 WebP。机器人会引用原消息回复。

### 配置群聊上下文

本地开发在 `config/config.yaml` 的 `ai.redis` 下填写 Redis 地址和限制。

```yaml
ai:
  redis:
    address: "127.0.0.1:6379"
    buffer_limit: 100
    retention: 2h
    context_limit: 30
```

Compose 部署在同一份环境文件中设置 `AI_REDIS_ADDRESS`、`AI_REDIS_BUFFER_LIMIT`、`AI_REDIS_RETENTION` 和 `AI_REDIS_CONTEXT_LIMIT`。地址填写宿主机可访问的 Redis 端口，留空时关闭缓存。

缓存按群读取最近 2 小时内的最多 100 条消息。提及或回复机器人时，最多带上自上次成功提交给 Letta 后的 30 条前文，并单独补上明确引用的消息。普通群消息先写入 Redis，确定性指令走原有路由。图片仅缓存占位和标识，直接附图或引用图片提问时才向 OpenQQ 取图。

## Minecraft 指令与服务器授权

在白名单群发送 `/list` 可查询该群绑定的 Minecraft 服务器。多个群可以共用一台服务器。未绑定时回复“未配置 RCON”。连接、认证、命令执行或响应解析失败时回复“RCON 异常”，详情记入机器人日志。

`/tps` 查询 Java 版 1.20.3 及更新版本服务器的 TPS、MSPT 和运行状态。在群里，踢人、封禁、解封、封禁名单和天气指令由群主和管理员执行。IP 管理指令支持 IPv4。机器人会记录写操作的操作者、目标服和执行结果，日志中的命令会省略原因文本。

本地在 `config/config.yaml` 中配置群绑定和私聊服务器授权。将示例地址、密码和 QQ 号替换为实际值。

```yaml
rcon:
  timeout: 3s
  servers:
    main:
      address: "127.0.0.1:25575"
      password: "填写密码"
  group_servers:
    "123456789": main
    "987654321": main
  private_user_servers:
    "100000001": ["*"]
    "100000002": [main]
```

`private_user_servers` 中的 QQ 号还需加入 `access.allowed_private_ids`。白名单私聊用户可以查询和管理自己获授权的服务器。`["*"]` 表示本次加载的全部 `rcon.servers`，省略授权时该用户没有可访问的服务器。

群里发送 `/servers` 会显示绑定服。私聊中发送 `/servers` 会列出授权服。有一台授权服时，可以直接发送 `/list` 或 `/kick Steve 请重连`。有多台时，在指令名后加 `--server <服务器标识>`，例如 `/kick --server main Steve 请重连`。标识含空格时使用双引号。

生产环境在 `--env-file` 指定的文件中将同一结构填入 `RCON_CONFIG`，使用单引号包裹单行 JSON。用 `ALLOWED_PRIVATE_IDS` 设置私聊白名单。

```dotenv
ALLOWED_PRIVATE_IDS=100000001,100000002
RCON_CONFIG='{"timeout":"3s","servers":{"main":{"address":"127.0.0.1:25575","password":"填写密码"}},"group_servers":{"123456789":"main","987654321":"main"},"private_user_servers":{"100000001":["*"],"100000002":["main"]}}'
```

## 单机容器部署

每套 Compose 部署只维护一份环境文件。以根目录的 `.env.example` 为模板，开发时使用 `.env`，部署时用 `--env-file` 指定服务器上的文件。ZeroBot 的 `BOT_ENV=production`、`ONEBOT_WS_URL` 和 `ONEBOT_TOKEN` 都在这份文件中填写，Compose 在创建容器时注入。Shell 已导出的同名变量优先于环境文件中的值。`config/.prod.env.example` 仅供单独运行 ZeroBot 时参考。

### 在开发机上构建并导出镜像

从仓库根目录执行以下命令，镜像标签须与环境文件中的 `ZEROBOT_IMAGE` 一致。构建只需 Go、Docker 和系统 CA 证书。开发机与服务器架构不同时，通过 `GOARCH` 指定目标架构。

```bash
./build-image.sh openqq-zerobot:0.1.0
docker save -o openqq-zerobot.tar openqq-zerobot:0.1.0
```

### 在服务器上导入镜像并核验配置

将镜像归档、`compose.yaml`、`.env.example` 和 `config/init-vector.sql` 上传到部署目录，保留相对路径。在该目录执行 `docker load -i openqq-zerobot.tar`，将镜像和标签导入服务器的 Docker 镜像库。

首次部署可用 `install -m 600 .env.example .env.prod` 创建环境文件。填写 OneBot 令牌和数据库密码，密码可用 `openssl rand -hex 32` 生成。启用模型时填写对应地址和密钥。编辑后执行以下命令，仅校验 Compose 配置。

```bash
docker compose --env-file ./.env.prod config --quiet
```

核验完成、准备启动服务时，使用同一份环境文件创建并启动容器。

```bash
docker compose --env-file ./.env.prod up -d
```

OpenQQ 和 MC 沿用宿主机已有服务。ZeroBot 使用宿主机网络，Redis 和 Letta 的发布地址由 BIND_ADDR 控制。PostgreSQL 使用命名卷，首次初始化自动启用 vector 扩展。已有数据卷更换密码时还需更新数据库角色密码。
