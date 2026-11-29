package handler

import (
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/helantianshen/openqq-zerobot/internal/minecraft"

	zero "github.com/wdvxdr1123/ZeroBot"
)

// List 回复群聊 Minecraft 在线玩家列表
func List(commands *minecraft.Commands) zero.Handler {
	return func(ctx *zero.Ctx) {
		players, err := commands.ListPlayers(ctx.Event.GroupID)
		if errors.Is(err, minecraft.ErrNotConfigured) {
			ctx.Send("未配置 RCON")
			return
		}
		if err != nil {
			log.Printf("Minecraft /list 失败，群号 %d：%v", ctx.Event.GroupID, err)
			ctx.Send("RCON 异常")
			return
		}
		if players.Online == 0 {
			ctx.Send(fmt.Sprintf("当前无人在线（0/%d）", players.Max))
			return
		}
		reply := fmt.Sprintf(
			"当前在线 %d/%d 人：%s",
			players.Online,
			players.Max,
			strings.Join(players.Names, "、"),
		)
		ctx.Send(reply)
	}
}
