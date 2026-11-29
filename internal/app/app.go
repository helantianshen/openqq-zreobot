// Package app 组装消息处理器和 OneBot 连接，管理机器人运行周期
package app

import (
	"github.com/helantianshen/openqq-zerobot/internal/config"
	"github.com/helantianshen/openqq-zerobot/internal/minecraft"

	zero "github.com/wdvxdr1123/ZeroBot"
	"github.com/wdvxdr1123/ZeroBot/driver"
)

// Run 注册指令并启动机器人，阻塞至框架退出
func Run(cfg config.Config) {
	registerCommands(cfg, minecraft.NewCommands(cfg.RCON))
	zero.RunAndBlock(&zero.Config{
		CommandPrefix: "/",
		Driver: []zero.Driver{
			driver.NewWebSocketClient(cfg.OneBotURL, cfg.OneBotToken),
		},
	}, nil)
}
