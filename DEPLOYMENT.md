# ZeroBot 服务器部署交接

在目标服务器部署 OpenQQ ZeroBot，通过现有 OpenQQ 的 OneBot v11 正向 WebSocket 接收 QQ 消息。部署使用开发机已填写的 `.env`。先验收其中指定测试群的文字和识图问答，群白名单与 Minecraft RCON 授权以交付配置为准。

服务器上的 AI 应按以下顺序检查、部署和验收。复用已有 OpenQQ、Minecraft、Compose 项目和持久化卷。日志和交接报告只记录状态、错误类型和必要的标识，令牌、密码、模型密钥与完整配置保存在服务器文件中。

## 1. 收齐交付文件

| 文件 | 用途 |
| --- | --- |
| `openqq-zerobot.tar` | 包含多群聊改动的 ZeroBot 镜像归档，标签与 `.env` 的 `ZEROBOT_IMAGE` 一致 |
| `compose.yaml` | 与镜像配套，向 ZeroBot 注入 `AI_GROUP_AGENTS` 等配置 |
| `.env` | 开发机已填写的实际环境文件，是本次部署的配置来源 |
| `config/init-vector.sql` | 新 PostgreSQL 数据卷的 pgvector 初始化脚本，按原路径上传 |
| `config/letta-agent.json` | 仅在目标 Letta 需新建 Agent 时上传。可按 `config/letta-agent.json.example` 准备，填入实际模型端点和已确认的公开服资料 |

在开发机从包含多群聊功能的源码及其配套 Dockerfile 构建镜像。先用 `uname -m` 确认目标机架构，`x86_64` 对应 `amd64`，`aarch64` 对应 `arm64`。以下以 `.env` 当前标签与 `amd64` 为例。

```bash
GOARCH=amd64 ./build-image.sh openqq-zerobot:0.1.0
docker save -o openqq-zerobot.tar openqq-zerobot:0.1.0
```

如果目标目录已经有部署，把新文件先上传到单独的暂存目录，留出备份原文件的机会。正式使用时将 `.env` 和 `compose.yaml` 放在同一部署目录，保留 `config/init-vector.sql` 的相对路径。

## 2. 核对目标服务器与现有实例

```bash
uname -m
docker info --format '{{.OSType}}/{{.Architecture}}'
docker compose version
docker compose ls
docker ps --format 'table {{.Names}}\t{{.Image}}\t{{.Ports}}'
```

- 升级时确认现有 Compose 项目名、部署目录、环境文件和 ZeroBot 容器。替换前在服务器上备份原配置与 `config/init-vector.sql`，并给正在运行的旧 ZeroBot 镜像保留一个回滚标签，避免导入同名标签后丢失引用。可从旧容器用 `docker inspect --format '{{.Image}}' 容器名` 取得镜像 ID，再执行 `docker image tag 镜像ID 回滚标签`。
- 确认提供 QQ 消息的 OpenQQ 账号、正向 WebSocket 地址和 OneBot Access Token。若同一账号已有 ZeroBot 实例接收事件，沿用它所属的部署或安排停旧启新的切换，验收时只保留一个响应实例。
- 核对 PostgreSQL、Letta、Redis 的现有项目、数据卷和端口。保留已有 Letta 数据时沿用它当前可用的数据库连接和凭据。已有 PostgreSQL 数据卷的角色密码不会随 `.env` 更新。
- 核对 `.env` 中的 `BOT_ENV=production`、`ONEBOT_WS_URL`、`LETTA_BASE_URL`、`AI_REDIS_ADDRESS`、`RCON_CONFIG` 和 `STICKERS_DIR`。ZeroBot 使用 Linux 宿主机网络，回环地址指向目标主机，Letta 和 Redis 地址应与实际发布端口对应。RCON 地址须从目标主机可达，群白名单、私聊白名单与 RCON 授权沿用交付值。`STICKERS_DIR` 指向目标机的贴图目录，核对挂载路径及运行 UID `65532` 的读权限。
- `BIND_ADDR` 默认使用 `127.0.0.1`，如服务有独立部署则使用现有可达地址。核对模型网关能被目标 Letta 容器访问。沿用本次交付的模型配置和密钥。

完成条件是明确本次用哪些现有服务、卷、项目名与端口，以及本次会启动或替换的容器。遇到端口冲突时先定位占用方，沿用已确认可用的服务或请用户确认端口调整。

## 3. 导入镜像并检查 Compose

在部署目录用 Bash 执行。升级时把 `project` 改为上一步查到的项目名。首次部署可用 `openqq-zerobot`。

```bash
project=openqq-zerobot
compose=(docker compose --project-name "$project" --env-file ./.env -f ./compose.yaml)

chmod 600 .env
test -f config/init-vector.sql
docker load -i ./openqq-zerobot.tar
"${compose[@]}" config --quiet
"${compose[@]}" config --images
docker image inspect --format '{{.Id}} {{.Os}}/{{.Architecture}}' openqq-zerobot:0.1.0
```

最后一行使用 `ZEROBOT_IMAGE` 实际标签。确认镜像平台与目标机匹配，Compose 渲染使用已导入的 ZeroBot 标签。Compose 会优先读取 Shell 中已导出的同名变量，请在无相关覆盖的 Shell 运行，并用 `config --quiet` 或 `config --images` 查看验证结果。

## 4. 准备 Letta 和 Redis

同项目的依赖已经正常运行时直接检查服务。首次部署且确认使用本项目的依赖时，启动以下三个服务。复用其他项目的依赖时，在该项目检查其状态并验证 `.env` 指向正确地址。

```bash
"${compose[@]}" up -d postgres letta redis
"${compose[@]}" ps postgres letta redis
"${compose[@]}" exec -T redis redis-cli ping
```

确认本项目 PostgreSQL 显示 `healthy`，启用缓存时 Redis 返回 `PONG`。在宿主机用 `curl` 和 `python3` 检查 Letta。把 `.env` 的 Letta URL 和 `AI_GROUP_AGENTS` 中待核对的 Agent ID 分别赋给 `letta_base_url` 和 `agent_id`，逐条检查。

```bash
curl --fail --silent --show-error "${letta_base_url%/}/v1/agents/${agent_id}" \
  | python3 -c 'import json, sys; a = json.load(sys.stdin); print(a["id"], a["llm_config"]["model"])'
```

- 已有 Agent 时，确认 HTTP 200、所属群和 `llm_config.model` 均符合预期。当前测试群的文字和图片都使用 `gpt-6-luna`，由 Agent 的 `llm_config` 决定。
- `.env` 只引用 Agent ID。目标 Letta 返回 404 且需保留旧对话、核心记忆时，先使用获准的 Letta 数据库备份恢复，再验证原 ID。缺少备份时记录为迁移阻塞项。
- 如果确认是全新部署，使用已填写的 Agent 配置在目标 Letta 新建专用 Agent。执行下方命令，将返回的新 ID 写入 `.env` 的 `AI_GROUP_AGENTS`。若同群还保留 `AI_GROUP_ID` 与 `LETTA_AGENT_ID`，把旧字段的 Agent ID 一并更新，再做 GET 检查。
- 每个 AI 群都必须在 `ALLOWED_GROUP_IDS` 中，每群使用独立 Agent。`AI_GROUP_AGENTS` 是单行 JSON 对象。测试群从交付映射中选取，仅添加已经获准启用的群。

```bash
curl --fail --silent --show-error -H 'Content-Type: application/json' \
  --data-binary @config/letta-agent.json "${letta_base_url%/}/v1/agents/" \
  | python3 -c 'import json, sys; print(json.load(sys.stdin)["id"])'
```

如果创建请求结果不明，先在目标 Letta 按 `name` 核对是否已创建，再决定是否重试。

## 5. 启动 ZeroBot 并验收

```bash
"${compose[@]}" config --quiet
"${compose[@]}" up -d --no-deps --pull never zerobot
"${compose[@]}" ps zerobot
"${compose[@]}" logs --tail=100 zerobot
```

先确认容器持续运行、日志显示 OneBot 已连接，随后按顺序验收。

1. 从白名单 QQ 账号私聊发送 `/ping`，收到 `pong`。
2. 在 `.env` 指定的测试群发送 `/list`，确认返回该群绑定的 Minecraft 服务器玩家列表。RCON 验收使用这条只读指令。
3. 在测试群发送 `@机器人 请用一句话介绍新玩家如何入服`，确认机器人引用原消息并给出文字回复。
4. 在同一条消息里 `@机器人`、附一张已知内容的 PNG 或 JPEG，再问一个能凭图片判断的问题。确认回复与图片实际内容相符。若失败，检查 ZeroBot 日志中的 OpenQQ `get_image`、Letta HTTP 状态及模型网关错误。
5. 启用 Redis 时，在发普通测试消息前后检查群消息流，确认 `last-generated-id` 出现或推进。把测试群号赋给 `group_id`。下方命令用于本项目的 Redis，复用外部 Redis 时对实际实例执行同样的检查。配置了额外获准测试群时，再逐群验证各自的 Agent 回复。

```bash
"${compose[@]}" exec -T redis redis-cli --raw XINFO STREAM \
  "openqq-zerobot:group-chat:${group_id}:messages" \
  | awk '$0 == "last-generated-id" { getline; print; exit }'
```

如果服务器上的 AI 无法操作 QQ，请让用户完成上述 QQ 操作并反馈结果，汇报时标明仍待确认的项目。

## 6. 故障恢复与报告

- 初次部署故障时，可用 `"${compose[@]}" stop zerobot` 暂停新实例；保留日志和数据卷，用于诊断和重试。
- 升级失败时，恢复部署前备份的 `compose.yaml`、`.env` 和原有配置文件，使用旧镜像的回滚标签重新创建 `zerobot`。例如在当前 Bash 创建命令的环境中临时使用 `ZEROBOT_IMAGE="$rollback_image" "${compose[@]}" up -d --no-deps --pull never zerobot`。恢复后重新检查 OneBot 和 `/ping`。
- 如果数据库或依赖服务也发生变更，先记录新旧版本、卷和当前故障。基于已有备份和目标版本的恢复方式处理，保留数据卷与现有 OpenQQ 会话。
- 交接报告写明目标目录、Compose 项目名、ZeroBot 镜像标签和 ID、容器状态、AI 群号、实际通过的验收项、待验证项与阻塞原因。实施了回滚时注明恢复结果。
