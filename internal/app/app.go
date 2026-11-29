// Package app 组装消息处理器和 OneBot 连接，管理机器人运行周期
package app

import (
	"github.com/helantianshen/openqq-zerobot/internal/config"
	"github.com/helantianshen/openqq-zerobot/internal/handler"

	zero "github.com/wdvxdr1123/ZeroBot"
	"github.com/wdvxdr1123/ZeroBot/driver"
)

// Run 注册指令并启动机器人，阻塞至框架退出
func Run(cfg config.Config) {
	registerCommands(cfg)
	zero.RunAndBlock(&zero.Config{
		CommandPrefix: "/",
		Driver: []zero.Driver{
			driver.NewWebSocketClient(cfg.OneBotURL, cfg.OneBotToken),
		},
	}, nil)
}

// registerCommands 按权限分组注册指令，管理员组在指令匹配后检查身份
func registerCommands(cfg config.Config) (public, admin *zero.Engine) {
	public, admin = zero.New(), zero.New()
	source := allowMessage(cfg)
	public.UsePreHandler(source)
	admin.UsePreHandler(source)
	admin.UseMidHandler(requireAdmin)
	public.OnFullMatch("/ping").Handle(handler.Ping)
	admin.OnFullMatch("/ping-admin").Handle(handler.Ping)
	return public, admin
}

// allowMessage 只放行已授权群和私聊用户
func allowMessage(cfg config.Config) zero.Rule {
	return func(ctx *zero.Ctx) bool {
		switch ctx.Event.MessageType {
		case "private":
			_, ok := cfg.AllowedPrivateIDs[ctx.Event.UserID]
			return ok
		case "group":
			_, ok := cfg.AllowedGroupIDs[ctx.Event.GroupID]
			return ok
		default:
			return false
		}
	}
}

// requireAdmin 在来源白名单通过后放行私聊，群聊按当前群的发送者角色鉴权
func requireAdmin(ctx *zero.Ctx) bool {
	if ctx.Event.MessageType == "private" {
		return true
	}
	if ctx.Event.MessageType == "group" {
		role := ""
		if ctx.Event.Sender != nil {
			role = ctx.Event.Sender.Role
		}
		// OpenQQ 的群消息可能省略角色，此时按当前群和发送者查询最新成员资料
		if role == "" {
			rsp := ctx.CallAction("get_group_member_info", zero.Params{
				"group_id": ctx.Event.GroupID,
				"user_id":  ctx.Event.UserID,
				"no_cache": true,
			})
			if rsp.Status == "ok" {
				role = rsp.Data.Get("role").String()
			}
		}
		if role == "owner" || role == "admin" {
			return true
		}
	}
	ctx.Break()
	ctx.Send("没有权限")
	return false
}
