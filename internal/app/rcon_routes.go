// RCON 指令的名称、用法与匹配规则
package app

import (
	"strings"
	"unicode"

	"github.com/helantianshen/openqq-zerobot/internal/handler"
	"github.com/helantianshen/openqq-zerobot/internal/minecraft"

	zero "github.com/wdvxdr1123/ZeroBot"
)

const rconMatchKey = "rconMatch"

type rconRoute struct {
	name        string
	command     minecraft.Command
	params      string
	privateOnly bool
}

type rconMatch struct {
	route      rconRoute
	arguments  string
	role       string
	hasNonText bool
}

var publicRCONRoutes = []rconRoute{
	{
		name:        "/list",
		command:     minecraft.List,
		privateOnly: true, // 群聊 /list 保留完整消息匹配
	},
	{
		name:    "/tps",
		command: minecraft.TickQuery,
	},
}

var adminRCONRoutes = []rconRoute{
	{
		name:    "/kick",
		command: minecraft.Kick,
		params:  "<玩家名> [原因]",
	},
	{
		name:    "/ban",
		command: minecraft.Ban,
		params:  "<玩家名> [原因]",
	},
	{
		name:    "/unban",
		command: minecraft.Pardon,
		params:  "<玩家名>",
	},
	{
		name:    "/banip",
		command: minecraft.BanIP,
		params:  "<IPv4|玩家名> [原因]",
	},
	{
		name:    "/unbanip",
		command: minecraft.PardonIP,
		params:  "<IPv4>",
	},
	{
		name:    "/banlist",
		command: minecraft.BanList,
		params:  "[players|ips]",
	},
	{
		name:    "/weather",
		command: minecraft.Weather,
		params:  "<clear|rain|thunder> [时长]",
	},
}

func registerRCON(engine *zero.Engine, commands *minecraft.Commands, routes []rconRoute) {
	engine.OnMessage(matchRCON(routes)).Handle(func(ctx *zero.Ctx) {
		matched := ctx.State[rconMatchKey].(*rconMatch)
		handler.RunRCON(ctx, commands, handler.RCONRequest{
			Command:    matched.route.command,
			Usage:      matched.route.usage(zero.OnlyPrivate(ctx)),
			Arguments:  matched.arguments,
			Role:       matched.role,
			HasNonText: matched.hasNonText,
		})
	})
}

func (route rconRoute) usage(private bool) string {
	usage := route.name
	if private {
		usage += " [--server <服务器标识>]"
	}
	if route.params != "" {
		usage += " " + route.params
	}
	return usage
}

// matchRCON 匹配完整的指令名，在鉴权前保留参数原文
func matchRCON(routes []rconRoute) zero.Rule {
	return func(ctx *zero.Ctx) bool {
		segments := ctx.Event.Message
		if len(segments) == 0 || segments[0].Type != "text" {
			return false
		}
		first := strings.TrimLeftFunc(segments[0].Data["text"], unicode.IsSpace)
		if !strings.HasPrefix(first, "/") {
			return false
		}

		text, hasNonText := first, false
		if len(segments) > 1 {
			var plain strings.Builder
			plain.WriteString(first)
			for _, segment := range segments[1:] {
				if segment.Type == "text" {
					plain.WriteString(segment.Data["text"])
					continue
				}
				hasNonText = true
				plain.WriteByte(' ')
			}
			text = plain.String()
		}

		name, arguments := text, ""
		if i := strings.IndexFunc(text, unicode.IsSpace); i >= 0 {
			name, arguments = text[:i], text[i:]
		}
		for _, route := range routes {
			if route.name == name && (!route.privateOnly || zero.OnlyPrivate(ctx)) {
				ctx.State[rconMatchKey] = &rconMatch{
					route:      route,
					arguments:  arguments,
					hasNonText: hasNonText,
				}
				return true
			}
		}
		return false
	}
}
