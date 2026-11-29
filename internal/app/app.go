// Package app 组装消息处理器和 OneBot 连接，管理机器人运行周期
package app

import (
	"github.com/helantianshen/openqq-zerobot/internal/chatcontext"
	"github.com/helantianshen/openqq-zerobot/internal/config"
	"github.com/helantianshen/openqq-zerobot/internal/minecraft"

	"github.com/redis/go-redis/v9"
	zero "github.com/wdvxdr1123/ZeroBot"
	"github.com/wdvxdr1123/ZeroBot/driver"
)

// Run 注册消息路由并启动机器人，阻塞至框架退出
func Run(cfg config.Config) {
	var history *chatcontext.Store
	if buffer := cfg.AI.Redis; buffer.Address != "" {
		// XADD 是追加操作，关闭客户端自动重试以避免重放已提交的写入
		cache := redis.NewClient(&redis.Options{Addr: buffer.Address, MaxRetries: -1})
		defer cache.Close()
		history = chatcontext.NewStore(
			cache,
			cfg.AI.GroupID,
			buffer.BufferLimit,
			buffer.ContextLimit,
			buffer.Retention,
		)
	}
	registerCommands(cfg, minecraft.NewCommands(cfg.RCON))
	registerGroupChat(cfg.AI, history)
	runBot(driver.NewWebSocketClient(cfg.OneBotURL, cfg.OneBotToken))
}

func runBot(oneBotDriver zero.Driver) {
	zero.RunAndBlock(&zero.Config{
		CommandPrefix: "/",
		// 保留提及段，避免其后面的文本在匹配时变成消息开头
		KeepAtMeMessage: true,
		Driver: []zero.Driver{
			oneBotDriver,
		},
	}, nil)
}
