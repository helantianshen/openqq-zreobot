# openqq-zerobot 项目企划与架构规划（MC 服务器群聊助手）

> 本文档为当前唯一有效规划，取代历史草案，作为容器编排搭建与后续 Go 端迭代的基准。

## 1. 项目定位与核心原则

面向 Minecraft 服务器的 QQ 群聊助手，基于现有 [openqq-zerobot](file:///home/helan/labs/openqq-zerobot/openqq-zerobot)（Go + ZeroBot v1.8.2 + OneBot v11 正向 WebSocket）构建。

核心设计原则：
1. **ZeroBot 作为唯一 QQ 消息网关**：所有群聊/私聊事件统一由 Go 端接收、鉴权、风控与路由，AI 引擎不直连 OneBot。
2. **优先按群聊隔离记忆**：每个允许启用 AI 的 QQ 群独立映射一个 Letta Agent，群与群之间物理/逻辑完全隔绝；群内成员画像与群公共设定在该群空间内独立维护，不跨群共享用户画像。
3. **重活外包、Go 端极简**：对话历史存储、自动窗口裁剪、滚动摘要、长期向量记忆与主模型推理全部交给 `Letta + PostgreSQL(pgvector)`；Go 端只负责接入、风控、确定性 `/` 指令、消息清洗与媒体/表情桥接。
4. **确定性与 AI 解耦**：`/` 开头的固定指令（如 `/ping`、`/list`）由 Go 端直接处理，模型故障不影响核心指令；聊天文本与模型输出严禁直接拼接为 MC 控制台命令。

---

## 2. 总体系统架构

```text
                       ┌────────────────────────────┐
                       │    OpenQQ (OneBot v11 WS)  │
                       │  127.0.0.1:3001 (+media)   │
                       └─────────────▲──────────────┘
                                     │ WebSocket / HTTP 拉取媒体
                                     ▼
┌──────────────────────────────────────────────────────────────────────────┐
│                 openqq-zerobot (Go / ZeroBot, --network host)            │
│                                                                          │
│  [1] 前置风控层: 群/私聊白名单、管理员鉴权、违禁词检测(撤回/禁言)        │
│  [2] 确定性指令层: /ping, /list(RCON), /server, /help, /collect, 管理指令 │
│  [3] 媒体与消息清洗: @昵称还原, reply引用反查, face查表, mface读summary,   │
│                      收藏表情(sub_type=1)->轻量VLM短句, 普通图->Base64     │
│  [4] 上下文调度与表情发送: Redis增量缓冲读取, [face:] / [sticker:] 发送   │
└───────┬──────────────────────────┬──────────────────────────┬────────────┘
        │ TCP (127.0.0.1:6379)     │ HTTP (127.0.0.1:8283)    │ RCON TCP
        ▼                          ▼                          ▼
┌───────────────┐        ┌──────────────────┐       ┌──────────────────────┐
│     Redis     │        │   Letta Server   │       │  Minecraft Server    │
│ - 群聊滑动缓冲 │        │ (Agent-per-Group)│       │  (只读 RCON / 状态)   │
│ - 表情识图缓存 │        └────────┬─────────┘       └──────────────────────┘
│ - 群->Agent映射│                 │ Docker 内网
│ - 触发冷却锁   │                 ▼
└───────────────┘        ┌──────────────────┐       ┌──────────────────────┐
                         │   PostgreSQL     │       │   外部模型 API       │
                         │   (pgvector)     │       │ - 主对话/多模态模型  │
                         │ Recall/Archival  │       │ - 轻量视觉模型(识图) │
                         └──────────────────┘       └──────────────────────┘
```

---

## 3. 容器编排规划（12GB 内存环境）

整套运行环境共 **4 个应用容器**（外加宿主机已有的 `OpenQQ` 与 `MC Server`），在 12GB 内存下资源极其充裕。

### 3.1 容器清单与网络拓扑

| 服务名 | 推荐镜像 | 网络与端口暴露 | 持久化卷 | 核心职责 |
| :--- | :--- | :--- | :--- | :--- |
| `postgres` | `pgvector/pgvector:pg16` | 仅 Compose 内部网络（`5432` 不对外暴露） | `pgdata:/var/lib/postgresql/data` | 存储 Letta 状态、全量对话历史与向量归档记忆 |
| `letta` | `letta/letta:0.16.8` | 仅绑定 `127.0.0.1:8283:8283` | `letta_data:/root/.letta` | 按群隔离的有状态 AI Agent 运行时与记忆管理 |
| `redis` | `redis:7-alpine` | 仅绑定 `127.0.0.1:6379:6379` | `redis_data:/data`（可选） | 群聊未触发增量消息缓冲、收藏表情 MD5 识图缓存、群冷却锁与 `group_id -> agent_id` 映射 |
| `zerobot` | 本项目 `openqq-zerobot` 镜像 | `--network host` | 宿主机挂载 `/path/stickers:/stickers` | QQ 消息网关、风控、RCON 指令、媒体清洗与 Letta 中转 |

### 3.2 编排与安全要点

1. **端口安全边界**：`letta`（`8283`）和 `redis`（`6379`）只绑定 `127.0.0.1` 供宿主机及 `--network host` 模式下的 `zerobot` 访问，严禁直接暴露到 `0.0.0.0` 公网；`postgres` 只在 Compose 内部 bridge 网络中由 `letta` 访问即可。
2. **资源与启动健康检查**：
   * `postgres` 配置 `pg_isready` 健康检查，`letta` 使用 `depends_on: condition: service_healthy` 等待其就绪后再启动。
   * `redis` 建议配置 `--maxmemory 512mb --maxmemory-policy allkeys-lru`（对 12GB 内存可按需放宽），避免缓存无限增长。
   * `letta` 需注入主对话模型及 Embedding 模型对应的 API Key / Base URL（支持 OpenAI / Anthropic / Gemini / 兼容端点）。
3. **与本仓库构建流程的联动**：
   * 本仓库采用 `CGO_ENABLED=0` 静态编译及 `FROM scratch`（`USER 65532:65532`）部署，未来在 Go 端新增 Redis / Letta / RCON / VLM 配置项时，须按 [AGENTS.MD](file:///home/helan/labs/openqq-zerobot/openqq-zerobot/AGENTS.MD) 同步更新 `internal/config/config.go`、`../config/config.yaml.example`、`../config/.prod.env.example`、`../.env.example` 与 `../compose.yaml` 中 ZeroBot 的环境变量。实际部署值统一保存在 Compose 指定的环境文件中。
   * 宿主机挂载给 `zerobot` 的表情包目录（如 `/stickers`）需确保 UID/GID `65532` 拥有读权限（若启用管理员 `/collect` 收录表情功能，则需写权限）。

---

## 4. Go 端（`openqq-zerobot`）核心职责划分

按照 `cmd/bot` → `internal/config` → `internal/app` → `internal/handler` / `internal/service` / `internal/repo` / `internal/infra` 组织代码。

### 4.1 Go 端不负责的部分（交由外部服务）
* 不维护长对话历史表与向量库；
* 不做上下文 Token 超限截断与滚动摘要；
* 不编写实体抽取或记忆冲突合并逻辑；
* 不直接编写复杂的多轮 Agent 思维链循环。

### 4.2 Go 端负责的核心职责

#### 1) 统一消息流水线与路由分发
群消息或私聊进入 ZeroBot 后按顺序执行：
1. **前置风控与权限拦截**：
   * 校验群/私聊白名单；
   * 违禁词匹配（命中后由具备群管理员权限的 Bot 账号执行撤回、禁言等处置，并阻断后续处理）。
2. **确定性 `/` 指令直通**：
   * 精确匹配 `/ping`、`/list`、`/server`、`/help`、`/notice` 及管理员管理指令；
   * 执行后直接回复，不写入 AI 缓冲、不触发 Letta。
3. **非指令消息分流**：
   * **群聊未 `@机器人`（且非回复机器人）**：清洗消息后写入 Redis 群聊增量队列（`group_buf:<group_id>`，建议限制保留最近 20~30 条、TTL 1 小时）；
   * **群聊 `@机器人`（或回复机器人消息）**：将提及机器人的原始 `at` 消息段传给聊天处理器。加群级并发锁/冷却（防多人同时刷屏），从 Redis 取出增量上下文并清理已消费缓冲，连同本次提问（含必要图片）发送给该群的 Letta Agent。
   * **私聊普通文本**：按 `user:<user_id>` 独立映射私聊 Agent 处理。

#### 2) 群聊上下文与多媒体清洗（基于 OpenQQ 实测格式）
将 `[]message.Segment` 统一转换为规范文本（如 `[14:05] 张三(QQ:809456206): ...`），并按以下实测特征处理多媒体：

| 消息类型 | OpenQQ 实测判定条件 | Go 端处理规则 |
| :--- | :--- | :--- |
| **`at` / `reply`** | `type == "at"` / `"reply"` | `at` 转为 `@昵称(QQ号)`；`reply` 从 Redis 短期消息索引中反查原消息摘要拼入上下文 |
| **系统小黄脸** | `type == "face"` | 用 `data["id"]` 查本地静态语义表转为 `[表情:xxx]`（零成本） |
| **商城表情** | `type == "mface"` | 直接取 `data["summary"]`（如 `[杂鱼]`），不下载、不调用视觉模型 |
| **收藏表情** | `type == "image"` 且 `data["sub_type"] == "1"`（辅助：`path` 含 `/Emoji/`） | **方式 B（缓存 + 轻量视觉转短句）**：先用 `data["file"]`（MD5 文件名）查 Redis 缓存；未命中且需识图时，从 `url`（`127.0.0.1:3001`）下载字节并用 `http.DetectContentType` 检查真实 MIME：静态图（`jpeg/png/webp`）调轻量 VLM 生成一句话描述并写入 Redis 缓存；若真实字节为 `image/gif`，直接跳过识图降级为 `[动图]` |
| **普通图片** | `type == "image"` 且 `data["sub_type"] == "0"`（辅助：`path` 含 `/Pic/`） | **方式 A（按需直传多模态）**：未 `@机器人` 时仅记 `[图片]` 占位；被 `@机器人` 或引用图片提问时从 `url` 下载字节，经 `http.DetectContentType` 确认非 `image/gif` 后转 Base64 传给 Letta 多模态接口；若真实字节为 `image/gif`，跳过处理降级为 `[动图]` |
| **视频 / 其他** | `type == "video"` 等 | 一律记为 `[视频]` 等占位符，不下载不处理 |

#### 3) Letta Agent 生命周期与记忆边界管理
* **按群懒创建（Lazy Init）**：在 Redis（或持久化映射）中维护 `group_id -> letta_agent_id`；白名单新群首次触发 AI 时，Go 端自动调用 Letta API 创建专属 Agent（`agent-group-<group_id>`），注入固定 `system` 提示词（包含服务器背景、可用 `/` 指令引导如“查人数请发送 `/list`”、以及允许使用的表情标签清单）与初始 Memory Blocks（如 `server_info`、`group_events`、`members_info`）。
* **群级记忆重置**：提供管理员指令用于重置某群 Agent 或重建群上下文。

#### 4) 表情包解析与发送桥接
* **约定输出标签**：Letta 在回复中按语境附带 `[face:滑稽]`（系统表情）或 `[sticker:server_lag]`（自定义图库标签）。
* **Go 端渲染发送**：正则剥离标签，系统表情转为 `message.Face(id)`，自定义标签从挂载的 `stickers/<标签>/` 目录随机挑选图片通过 `message.ImageBytes(data)` 发送回原群。

---

## 5. 功能全景清单

### 5.1 核心基础与 MC 服务器功能（Go 端直连）
* **`/ping`**：链路连通性探测（已实现）。
* **`/list`**：通过 RCON 执行固定只读命令 `list`，解析并回复当前在线人数与玩家名单（区分有人、无人、连接失败、格式异常文案；严禁拼接模型或用户输入为 RCON 命令）。
* **`/server` & `/help`**：返回服主配置的服务器版本、地址、模组包指引与当前机器人可用指令说明。
* **`/notice`**：查看/设置（管理员）当前服务器维护或活动公告。

### 5.2 AI 群聊与持久化记忆功能（ZeroBot + Letta + Redis）
* **上下文连贯群聊**：`@机器人` 时携带未触发期间的增量群聊背景与 `reply` 引用链进行自然问答与追问。
* **群内长期记忆（按群隔离）**：在单群内长期记住该群 MC 玩家的 QQ 与游戏 ID 映射、分工/偏好、公共建筑位置与群内历史事件，且绝不跨群泄露。
* **指令引导联动**：玩家在自然语言中询问实时在线人数等状态时，AI 引导使用 `/list` 等确定性指令。
* **多模态看图与表情交互**：看懂群友发送的静态截图/报错图与收藏表情梗图，并在回复中发送系统小黄脸或本地 MC 梗图库表情包。

### 5.3 群管理与运营扩展功能（Go 端前置控制）
* **违禁词与风控（需 Bot 具备管理员权限）**：匹配预设违禁词后自动撤回消息、按规则警告或禁言，支持管理员通过指令动态增删违禁词库。
* **群管运维指令**：
  * `/collect <标签>`：管理员引用群友发送的图片/表情包，将其收录进本地 `stickers/<标签>/` 表情包库；
  * 群 AI 开关 / 冷却配置 / 重置当前群 AI 记忆指令；
  * 后续按需扩展：群内约玩报名、公共坐标查询 `/where`。

---

## 6. 分期实施路线

1. **阶段 1：容器编排与基础网关就绪（当前下一步）**
   * 搭建 `docker-compose.yml`（`postgres(pgvector)` + `letta` + `redis`），验证 Letta REST API 与持久化卷重启恢复；
   * 扩展 `openqq-zerobot` 配置体系（Redis、Letta、RCON、白名单与管理员配置）。
2. **阶段 2：MC 确定性指令与风控底座**
   * 落地 RCON 只读客户端与 `/list`、`/server`、`/help` 指令；
   * 搭建前置中间件骨架（白名单过滤、管理员权限校验、违禁词拦截）。
3. **阶段 3：Letta AI 对话与按群记忆打通**
   * 实现消息段清洗（`at` / `reply` / `face` / `mface`）、Redis 群聊增量缓冲、群 Agent 懒创建与 `@机器人` 触发闭环；
   * 验证两个无关联群同时使用时记忆完全隔离、重造容器后群记忆保留。
4. **阶段 4：图片多模态、表情包收发与扩展**
   * 接入普通图片转 Base64 直传 Letta（方式 A）与收藏表情 `file` 缓存 + 轻量 VLM 转短句（方式 B），加上 `image/gif` 降级保护；
   * 落地 `[face:]` / `[sticker:]` 表情发送及管理员 `/collect` 收录与违禁词管理指令。
