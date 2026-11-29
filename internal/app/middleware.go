package app

import (
	"github.com/helantianshen/openqq-zerobot/internal/config"

	zero "github.com/wdvxdr1123/ZeroBot"
)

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
	switch ctx.Event.MessageType {
	case "private":
		return true
	case "group":
		role := groupSenderRole(ctx)
		if role == "owner" || role == "admin" {
			return true
		}
	}

	ctx.Send("没有权限")
	return false
}

// groupSenderRole 在 OpenQQ 省略消息角色时查询当前群的成员资料
func groupSenderRole(ctx *zero.Ctx) string {
	if role := ctx.Event.Sender.Role; role != "" {
		return role
	}

	response := ctx.CallAction("get_group_member_info", zero.Params{
		"group_id": ctx.Event.GroupID,
		"user_id":  ctx.Event.UserID,
		"no_cache": true,
	})
	if response.Status != "ok" {
		return ""
	}
	return response.Data.Get("role").String()
}
