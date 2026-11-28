# 机器人工程规范

- 本仓库负责 ZeroBot 应用。OpenQQ 由部署环境提供，通过 OneBot 正向 WebSocket 连接。保持现有 OpenQQ 容器、数据目录和网络配置。
- 开发时从仓库根目录运行 `go run ./cmd/bot`，通过 Viper 读取 `config/config.yaml`。首次使用从 `config/example.config.yaml` 复制并填写。
- 生产配置从 `config/.example.prod.env` 复制到 `config/.prod.env`，按每行一个 `KEY=value` 填写，值按原文读取，省略外层引号。其中 `BOT_ENV=production` 由构建脚本读取、校验并写入镜像。配置变更须同步开发和生产示例、加载逻辑及镜像构建参数。真实配置仅保存在本地。
- 在配有 Go、Docker 和系统 CA 证书的 Linux 开发机执行 `./build-image.sh openqq-zerobot:0.1.0`，版本按发布调整。构建架构默认与开发机相同，跨架构时指定服务器对应的 GOARCH。构建脚本读取 config/.prod.env，将生产配置写入镜像环境变量。镜像及导出的归档含有可读取的访问令牌，按凭据管理。
- 本地执行 `docker save -o openqq-zerobot.tar openqq-zerobot:0.1.0`，上传归档至服务器后执行 `docker load -i openqq-zerobot.tar`。同机 Linux OpenQQ 已映射到宿主机回环地址时，使用 `docker run -d --name zerobot --restart unless-stopped --network host openqq-zerobot:0.1.0`。首次验证用另一账号私聊发送 /ping，确认收到 pong。
## 代码组织

- `cmd/bot` 负责调用配置加载函数、报告启动错误并启动应用。`internal/config` 统一选择配置来源、校验配置并返回具体类型；由进程入口决定是否退出。
- `internal/app` 显式组装依赖、注册指令并管理运行周期。`internal/handler` 按业务组织指令处理。出现独立业务规则或持久化需求时，再分别引入 service 或 repo，由调用方显式传入依赖。
- 修改启动或配置逻辑后，验证开发和生产两条加载路径，并从 `./cmd/bot` 构建实际入口。

- AGENTS.MD 与 CLAUDE.MD 同次修改，交付前执行 `cmp AGENTS.MD CLAUDE.MD` 确认内容一致。

## Git 开发流程

1. 从最新的 `origin/main` 创建工作分支，使用 `<类型>/<主题>` 命名。主题使用小写英文，多个单词用连字符连接，如 `feature/group-help`。
2. 在工作分支上提交，标题使用 `<类型>: <中文摘要>`，冒号为半角，后接一个空格。按每次提交的实际用途选取前缀。
3. 只推送工作分支，通过以 `main` 为目标的 Pull Request 合并所有变更，包括文档和紧急修复。禁止直接或强制推送到远端 `main`。同一任务的后续提交推送到原工作分支，更新已有 PR。
4. Agent 在用户授权范围内执行分支、提交、推送、创建 PR 和合并操作。

| 用途 | 分支前缀 | 提交标题示例 |
| --- | --- | --- |
| 新功能 | `feature/` | `feat: 添加群聊帮助指令` |
| 重构 | `refactor/` | `refactor: 抽离配置校验逻辑` |
| 缺陷修复 | `fix/` | `fix: 修复群聊回复目标错误` |
| 文档 | `docs/` | `docs: 补充部署步骤` |
| 测试 | `test/` | `test: 覆盖令牌为空的情况` |
| 工程维护 | `chore/` | `chore: 更新开发依赖` |
