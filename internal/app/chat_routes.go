// 按群注册独立的 Letta 客户端和群聊上下文
package app

import (
	"github.com/helantianshen/openqq-zerobot/internal/chatcontext"
	"github.com/helantianshen/openqq-zerobot/internal/config"
	"github.com/helantianshen/openqq-zerobot/internal/handler"
	"github.com/helantianshen/openqq-zerobot/internal/letta"

	"github.com/redis/go-redis/v9"
	zero "github.com/wdvxdr1123/ZeroBot"
)

func registerGroupChat(cfg config.AIConfig, cache *redis.Client) {
	if len(cfg.MessageURLs) == 0 {
		return
	}
	handlers := make(map[int64]zero.Handler, len(cfg.MessageURLs))
	for groupID, messageURL := range cfg.MessageURLs {
		var history *chatcontext.Store
		if cache != nil {
			history = chatcontext.NewStore(
				cache,
				groupID,
				cfg.Redis.BufferLimit,
				cfg.Redis.ContextLimit,
				cfg.Redis.Retention,
			)
		}
		handlers[groupID] = handler.GroupChat(letta.NewClient(messageURL), history)
	}

	enabledGroup := func(ctx *zero.Ctx) bool {
		_, enabled := handlers[ctx.Event.GroupID]
		return enabled
	}
	zero.New().OnMessage(zero.OnlyGroup, enabledGroup).Handle(func(ctx *zero.Ctx) {
		handlers[ctx.Event.GroupID](ctx)
	})
}
