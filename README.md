# openqq-zreobot

基于 Go 和 ZeroBot 的 QQ 机器人，通过 OneBot v11 正向 WebSocket 连接已部署的 OpenQQ。私聊或群聊发送 `/ping`，机器人会在当前会话回复 `pong`。

## 本地开发

使用 go.mod 指定的 Go 版本，在仓库根目录复制开发配置，填写 OpenQQ 的 WebSocket 地址和 OneBot Access Token 后启动。

```bash
cp -n config/example.config.yaml config/config.yaml
go run ./cmd/bot
```

## 容器部署

在 Linux 开发机上执行 `cp -n config/.example.prod.env config/.prod.env`，填入生产地址和令牌，保留 `BOT_ENV=production`。本地构建镜像并导出，跨架构构建时为脚本设置服务器对应的 `GOARCH`。

```bash
./build-image.sh openqq-zerobot:0.1.0
docker save -o openqq-zerobot.tar openqq-zerobot:0.1.0
```

将归档安全传至服务器。镜像环境变量包含生产令牌，请限制镜像及归档的访问权限。以下命令适用于 OpenQQ 已通过同一 Linux 主机提供服务的部署环境。

```bash
docker load -i openqq-zerobot.tar
docker run -d --name zerobot --restart unless-stopped --network host openqq-zerobot:0.1.0
```
