# openqq-zreobot

基于 Go 和 ZeroBot 的 QQ 机器人，通过 OneBot v11 正向 WebSocket 连接已部署的 OpenQQ。私聊或群聊发送 `/ping`，机器人会在当前会话回复 `pong`。

## 本地开发

使用 go.mod 指定的 Go 版本，在仓库根目录复制开发配置，填写 OpenQQ 的 WebSocket 地址和 OneBot Access Token 后启动。

```bash
cp -n config/config.yaml.example config/config.yaml
go run ./cmd/bot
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
