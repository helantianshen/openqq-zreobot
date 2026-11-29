package handler

import (
	"errors"
	"fmt"
	"log"
	"log/slog"
	"strings"

	"github.com/helantianshen/openqq-zerobot/internal/minecraft"

	zero "github.com/wdvxdr1123/ZeroBot"
)

// List 回复群聊 Minecraft 在线玩家列表
func List(commands *minecraft.Commands) zero.Handler {
	return func(ctx *zero.Ctx) {
		players, err := commands.ListPlayers(ctx.Event.GroupID)
		if errors.Is(err, minecraft.ErrNotConfigured) {
			Reply(ctx, "未配置 RCON")
			return
		}
		if err != nil {
			log.Printf("Minecraft /list 失败，群号 %d：%v", ctx.Event.GroupID, err)
			Reply(ctx, "RCON 异常")
			return
		}
		if players.Online == 0 {
			Reply(ctx, fmt.Sprintf("当前无人在线（0/%d）", players.Max))
			return
		}
		reply := fmt.Sprintf(
			"当前在线 %d/%d 人：%s",
			players.Online,
			players.Max,
			strings.Join(players.Names, "、"),
		)
		Reply(ctx, reply)
	}
}

// RCONRequest 保存群聊匹配和鉴权后的指令信息
type RCONRequest struct {
	Command   minecraft.Command
	Usage     string
	Arguments string
	Role      string
}

// RunRCON 执行匹配的群聊命令并回复发起者
func RunRCON(ctx *zero.Ctx, commands *minecraft.Commands, request RCONRequest) {
	reply, err := commands.Run(request.Command, minecraft.Invocation{
		GroupID:   ctx.Event.GroupID,
		UserID:    ctx.Event.UserID,
		Role:      request.Role,
		Arguments: request.Arguments,
	})
	switch {
	case errors.Is(err, minecraft.ErrInvalidArguments):
		reply = "用法：" + request.Usage
	case errors.Is(err, minecraft.ErrNotConfigured):
		reply = "未配置 RCON"
	case errors.Is(err, minecraft.ErrTickQueryUnsupported):
		reply = "当前服务端不支持 tick query 查询"
	case err != nil:
		// 写指令的失败已随审计记录，读指令在回复处记录故障
		if !request.Command.Writes() {
			slog.Warn("Minecraft 查询失败",
				"group_id", ctx.Event.GroupID,
				"command", request.Command,
				"error", err,
			)
		}
		reply = "RCON 异常"
		if errors.Is(err, minecraft.ErrTickQueryResponse) {
			reply = "收到了服务器回复，但暂时无法解析性能数据"
		}
	}
	ReplyToGroup(ctx, reply)
}
