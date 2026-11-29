# MC RCON 新增指令实现规格说明

本文保留指令的初始设计，当前行为和权限以 [README 的 Minecraft 指令说明](../README.md#minecraft-指令与服务器授权)为准。

> 本文档面向代码实现（对应仓库 `openqq-zerobot`），整理在已接通 MC Java 版 RCON 与群身份识别基础上的新增指令需求、原版命令映射、权限校验、参数安全规则、解析格式及测试要求。

---

## 1. 现状与实现约束

* **工程位置**：当前项目已通过 `internal/app/app.go` 中的 `registerCommands(cfg, minecraft.NewCommands(cfg.RCON))` 注册 Minecraft 指令（已实现 `/list`）。
* **核心原则**：
  1. **固定命令模板 + 严格参数校验**：只允许将通过白名单校验的参数拼接到固定的原版控制台命令中；**严禁**透传任意 RCON 命令。
  2. **不走 AI 链路**：所有指令均为确定性 `/` 前缀指令，直接由 Go 端处理并回复。
  3. **多服务器兼容**：沿用现有 `cfg.RCON` 路由与客户端封装方式，按现有 `handler` / `minecraft` 代码风格实现。

---

## 2. 权限分级规则

| 权限级别 | 适用场景 | 判定逻辑 |
| :--- | :--- | :--- |
| **普通玩家可用** | 群聊（已授权群）及已授权私聊 | 沿用现有消息准入规则，所有放行用户均可触发 |
| **仅管理员可用** | 仅限已授权群聊中的 `admin` 或 `owner` | 优先检查 `ctx.Event.Sender.Role == "owner" \|\| ctx.Event.Sender.Role == "admin"`；若事件中 `Sender` 为空或 `Role == ""`，调用 `ctx.GetGroupMemberInfo(ctx.Event.GroupID, ctx.Event.UserID, true)` 兜底读取 `role` 字段。私聊或普通群员 `member` 一律拒绝执行 |

* **无权限统一响应**：不向 RCON 发送任何请求，直接回复提示（如 `@操作者 仅群管理员或群主可执行该指令`）。

---

## 3. 指令详细规格

### 3.1 查看 TPS 与 MSPT（普通玩家可用）

* **QQ 指令**：`/tps`
* **权限**：普通玩家（`member` / `admin` / `owner` / 已授权私聊）
* **参数规则**：不接受额外参数（去掉首尾空白后仅匹配命令本身，带多余参数时不触发或提示用法）。
* **底层原版 RCON 命令**：`tick query`
  * *版本说明*：`tick query` 为 Minecraft Java 原版 `1.20.3+` 引入的命令。若服务器低于此版本返回未知命令错误（如包含 `Unknown or incomplete command`），需向用户提示“当前服务端版本不支持 `tick query` 查询”。
* **原版典型输出格式**：
  * 正常运行：
    ```text
    Target tick rate: 20.0 per second.
    Average time per tick: 12.4ms (Target: 50.0ms).
    Percentiles: P50: 11.2ms, P95: 18.5ms, P99: 24.1ms.
    The game is running normally.
    ```
  * 卡顿跑不满：
    ```text
    Target tick rate: 20.0 per second.
    Average time per tick: 64.2ms (Target: 50.0ms).
    Percentiles: P50: 58.1ms, P95: 115.3ms, P99: 142.8ms.
    The game is running, but can't keep up with the target tick rate.
    ```
* **解析与展示逻辑**：
  1. 解析 `Target tick rate`（如 `20.0`）、`Average time per tick`（平均 MSPT，如 `12.4`）、目标单刻耗时（通常 `50.0ms`，若未解析到则用 `1000.0 / targetTickRate`）、以及 `P50`、`P95`、`P99`。
  2. 计算等效 TPS：
     * 若 `avgMSPT <= 1000.0/targetTickRate`，等效 TPS 等于 `targetTickRate`（通常 `20.0`）；
     * 若 `avgMSPT > 1000.0/targetTickRate`，等效 TPS = `1000.0 / avgMSPT`（保留 1 位小数）。
  3. 判断状态文案：`normal`（`running normally`）或 `lagging`（`can't keep up`）。
  4. **群聊防刷屏**：建议按群（或全局 RCON 目标）增加短冷却或结果缓存（例如 `3~5 秒`），避免多人连刷。
  5. **回包无法识别时**：给出独立提示（如 `收到了服务器回复，但暂时无法解析性能数据`），并记录原始回包日志。

---

### 3.2 踢出玩家（仅管理员/群主）

* **QQ 指令**：`/kick <玩家名> [原因]`
* **权限**：仅群内 `admin` / `owner`
* **参数校验**：
  * `<玩家名>` 必填，必须严格匹配 `^[A-Za-z0-9_]{3,16}$`。**严禁放行 `@a`、`@p`、`@e`、`@r` 等 MC 选择器**。
  * `[原因]` 可选，须剔除 `\r`、`\n` 及其他 ASCII 控制字符，去除首尾空白后限制最大长度（建议 ≤ `100` 个字符 / rune）。
* **底层原版 RCON 命令**：
  * 无原因：`kick <player>`
  * 有原因：`kick <player> <reason>`
* **返回与边界处理**：
  * 成功：回包通常包含 `Kicked <player>`，回复群聊确认已踢出（附带原因）。
  * 玩家不在线：回包通常包含 `No player was found`，提示该玩家当前不在线。
  * 缺参或玩家名非法：回复明确用法示例 `/kick <玩家名> [原因]`。

---

### 3.3 封禁、解封与名单查询（仅管理员/群主）

#### A. 封禁玩家
* **QQ 指令**：`/ban <玩家名> [原因]`
* **权限**：仅群内 `admin` / `owner`
* **参数校验**：`<玩家名>` 严格匹配 `^[A-Za-z0-9_]{3,16}$`（禁止选择器）；`[原因]` 规则同 `/kick`。
* **底层原版 RCON 命令**：`ban <player>` 或 `ban <player> <reason>`
* **边界处理**：
  * 成功封禁：回包通常包含 `Banned <player>`；
  * 已在封禁列表中：回包通常包含 `already banned`（如 `Nothing changed. The player is already banned`），如实提示该玩家已被封禁。

#### B. 解除玩家封禁
* **QQ 指令**：`/unban <玩家名>`
* **权限**：仅群内 `admin` / `owner`
* **参数校验**：`<玩家名>` 严格匹配 `^[A-Za-z0-9_]{3,16}$`，不允许额外多余参数。
* **底层原版 RCON 命令**：`pardon <player>`
* **边界处理**：
  * 成功解封：回包通常包含 `Unbanned <player>`；
  * 玩家未被封禁：回包通常包含 `isn't banned`（如 `Nothing changed. The player isn't banned`），如实提示。

#### C. 封禁 IP
* **QQ 指令**：`/banip <IP|玩家名> [原因]`
* **权限**：仅群内 `admin` / `owner`
* **参数校验**：
  * `<target>` 必须满足以下二选一：
    1. 使用标准库 `netip.ParseAddr` 校验通过的合法 IP 地址（禁止带 CIDR 掩码或端口）；
    2. 严格匹配 `^[A-Za-z0-9_]{3,16}$` 的在线玩家名（禁止 `@` 选择器）。
  * `[原因]` 规则同 `/kick`。
* **底层原版 RCON 命令**：`ban-ip <target>` 或 `ban-ip <target> <reason>`
* **边界处理**：若传入玩家名但该玩家不在线，或 IP 已被封禁，按 RCON 回包提示对应结果。

#### D. 解除 IP 封禁
* **QQ 指令**：`/unbanip <IP>`
* **权限**：仅群内 `admin` / `owner`
* **参数校验**：`<IP>` 必须通过 `netip.ParseAddr` 校验为合法 IP（此命令不支持传玩家名）。
* **底层原版 RCON 命令**：`pardon-ip <ip>`

#### E. 查询封禁列表
* **QQ 指令**：`/banlist [players|ips]`
* **权限**：仅群内 `admin` / `owner`
* **参数校验**：
  * 无参数 → 执行 `banlist`
  * 参数为 `players` → 执行 `banlist players`
  * 参数为 `ips` → 执行 `banlist ips`
  * 其他参数 → 拒绝执行并提示用法 `/banlist [players|ips]`
* **边界处理**：
  * 若名单为空（如回包包含 `There are no bans`），回复当前无封禁记录；
  * 若封禁条目较多，回复时注意适当截断或分行整理，避免单条 QQ 消息过长被截断或刷屏。

---

### 3.4 天气控制（仅管理员/群主）

* **QQ 指令**：`/weather <clear|rain|thunder> [时长]`
* **权限**：仅群内 `admin` / `owner`
* **参数校验**：
  * 第 1 参数（天气类型）必须严格匹配白名单，并支持常用中文别名映射：
    * `clear` / `晴` / `晴天` → `clear`
    * `rain` / `雨` / `下雨` → `rain`
    * `thunder` / `雷` / `雷暴` → `thunder`
  * 第 2 参数（`[时长]`，可选）：
    * 允许格式：纯正整数（表示 ticks，如 `6000`），或正整数加 `s`（秒，如 `300s`）、`m`（分钟，如 `10m`），正则示例 `^[1-9][0-9]{0,6}[sm]?$`；
    * 增加合理上限校验（例如数值部分不超过 `1000000`），禁止负数、小数、0 或非法字符；
    * 不传时长时由原版默认随机持续时间。
* **底层原版 RCON 命令**：
  * 无时长：`weather <clear|rain|thunder>`
  * 有时长：`weather <clear|rain|thunder> <duration>`

---

## 4. 安全与可观测性要求

1. **输入防注入**：
   * 玩家名统一使用 `^[A-Za-z0-9_]{3,16}$`，彻底杜绝 `@a` / `@e` / 空格 / 分号 / 换行符注入；
   * 理由文本统一做控制字符清洗（剥离 `\r`、`\n`、`\t` 等并规范空格）。
2. **写操作审计日志**：
   * 对 `kick`、`ban`、`ban-ip`、`pardon`、`pardon-ip`、`weather` 等所有改变服务器状态的命令，每次执行都在服务日志中记录：
     * 群号（`GroupID`）
     * 操作者 QQ（`UserID`）与群身份（`Role`）
     * 实际发往 RCON 的完整命令（或脱敏后的命令）
     * 执行结果 / RCON 原始响应或错误原因
3. **群聊回复格式**：
   * 延续 `/list` 的交互风格，群聊中 `@` 发起请求的群友并附简洁中文结果；
   * RCON 超时或连接失败时给出统一友好提示，不向群内暴露底层敏感连接配置或密码。

---

## 5. 测试验收清单（供实现时编写单元测试与联调）

1. **权限测试**：
   * 普通群员触发 `/tps` 放行，触发 `/kick`、`/ban*`、`/unban*`、`/banlist`、`/weather` 时被拦截且不发 RCON 请求；
   * 私聊用户触发管理员命令时被拦截；
   * 群内 `admin` / `owner` 触发管理命令放行（包含事件 `Sender.Role` 为空时通过 `GetGroupMemberInfo` 兜底的分支测试）。
2. **参数校验测试**：
   * `/kick @a`、`/ban @p`、`/kick ab`（过短）、`/ban a\nstop`（换行注入）、`/unbanip 999.999.1.1`、`/weather storm`、`/weather clear -10`、`/banlist all` 均应被参数校验拒绝。
   * 合法中文别名 `/weather 晴 10m`、带空格理由 `/kick Steve 恶意挂机 影响刷怪` 应正确组装命令。
3. **`tick query` 解析测试**：
   * 覆盖“正常满 20 TPS”“MSPT > 50 跑不满（验证等效 TPS 计算）”“低版本不支持 `tick query`”“未知格式回包”四类用例。
4. **工程验证**：
   * 所有新增或修改的测试通过 `go test ./...`；
   * 使用 `go build ./cmd/bot` 确认主入口编译无误（遵循纯 Go 构建约束）。
