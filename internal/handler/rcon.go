package handler

import (
	"errors"
	"log/slog"
	"strconv"
	"strings"

	"github.com/helantianshen/openqq-zerobot/internal/minecraft"

	zero "github.com/wdvxdr1123/ZeroBot"
)

// List 回复群聊 Minecraft 在线玩家查询
func List(commands *minecraft.Commands) zero.Handler {
	return func(ctx *zero.Ctx) {
		RunRCON(ctx, commands, RCONRequest{
			Command: minecraft.List,
			Usage:   "/list",
		})
	}
}

// Servers 回复当前会话能够访问的服务器标识
func Servers(commands *minecraft.Commands) zero.Handler {
	return func(ctx *zero.Ctx) {
		ids := commands.ServerIDs(rconInvocation(ctx))
		if len(ids) == 0 {
			Reply(ctx, missingServerReply(ctx))
			return
		}
		if ctx.Event.MessageType == "group" {
			Reply(ctx, "当前绑定服务器："+ids[0])
			return
		}
		for i, id := range ids {
			if strings.ContainsAny(id, " \t\r\n\"") {
				ids[i] = strconv.Quote(id)
			}
		}
		Reply(ctx, "可访问的服务器：\n"+strings.Join(ids, "\n"))
	}
}

// RCONRequest 保存匹配和鉴权后的指令信息
type RCONRequest struct {
	Command    minecraft.Command
	Usage      string
	Arguments  string
	Role       string
	HasNonText bool
}

// RunRCON 执行匹配的命令并引用原消息回复
func RunRCON(ctx *zero.Ctx, commands *minecraft.Commands, request RCONRequest) {
	send := Reply
	if ctx.Event.MessageType == "group" && request.Command != minecraft.List {
		send = ReplyToGroup
	}
	usage := "用法：" + request.Usage
	if request.HasNonText {
		send(ctx, usage)
		return
	}

	call := rconInvocation(ctx)
	call.Role = request.Role
	call.Arguments = request.Arguments
	result, err := commands.Run(request.Command, call)
	reply := result.Text
	switch {
	case errors.Is(err, minecraft.ErrInvalidArguments):
		reply = usage
	case errors.Is(err, minecraft.ErrNotConfigured):
		reply = missingServerReply(ctx)
	case errors.Is(err, minecraft.ErrServerRequired):
		reply = "请选择服务器，使用 --server <服务器标识>，发送 /servers 查看可用服务器"
	case errors.Is(err, minecraft.ErrServerDenied):
		reply = "无法访问该服务器"
	case errors.Is(err, minecraft.ErrTickQueryUnsupported):
		reply = "当前服务端不支持 tick query 查询"
	case err != nil:
		// 写指令的失败已随审计记录，读指令在回复处记录故障
		if !request.Command.Writes() {
			slog.Warn("Minecraft 查询失败",
				"group_id", call.GroupID,
				"user_id", call.UserID,
				"command", request.Command,
				"error", err,
			)
		}
		reply = "RCON 异常"
		if errors.Is(err, minecraft.ErrTickQueryResponse) {
			reply = "收到了服务器回复，但暂时无法解析性能数据"
		}
	}
	if call.GroupID == 0 && result.ServerID != "" {
		reply = "[" + result.ServerID + "] " + reply
	}
	send(ctx, reply)
}

func rconInvocation(ctx *zero.Ctx) minecraft.Invocation {
	call := minecraft.Invocation{UserID: ctx.Event.UserID}
	if ctx.Event.MessageType == "group" {
		call.GroupID = ctx.Event.GroupID
	}
	return call
}

func missingServerReply(ctx *zero.Ctx) string {
	if ctx.Event.MessageType == "private" {
		return "未配置可访问的服务器"
	}
	return "未配置 RCON"
}
