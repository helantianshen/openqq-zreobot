// 将群问答入口限制在启用 AI 的群
package app

import (
	"github.com/helantianshen/openqq-zerobot/internal/chatcontext"
	"github.com/helantianshen/openqq-zerobot/internal/config"
	"github.com/helantianshen/openqq-zerobot/internal/handler"
	"github.com/helantianshen/openqq-zerobot/internal/letta"

	zero "github.com/wdvxdr1123/ZeroBot"
)

func registerGroupChat(cfg config.AIConfig, history *chatcontext.Store) {
	if cfg.GroupID == 0 {
		return
	}
	inTestGroup := func(ctx *zero.Ctx) bool {
		return ctx.Event.GroupID == cfg.GroupID
	}
	client := letta.NewClient(cfg.MessageURL)
	zero.New().OnMessage(zero.OnlyGroup, inTestGroup).Handle(handler.GroupChat(client, history))
}
