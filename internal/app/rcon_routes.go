// 群聊 RCON 指令的名称、用法与匹配规则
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
	name    string
	command minecraft.Command
	usage   string
}

type rconMatch struct {
	route      rconRoute
	arguments  string
	role       string
	hasNonText bool
}

var publicRCONRoutes = []rconRoute{
	{
		name:    "/tps",
		command: minecraft.TickQuery,
		usage:   "/tps",
	},
}

var adminRCONRoutes = []rconRoute{
	{
		name:    "/kick",
		command: minecraft.Kick,
		usage:   "/kick <玩家名> [原因]",
	},
	{
		name:    "/ban",
		command: minecraft.Ban,
		usage:   "/ban <玩家名> [原因]",
	},
	{
		name:    "/unban",
		command: minecraft.Pardon,
		usage:   "/unban <玩家名>",
	},
	{
		name:    "/banip",
		command: minecraft.BanIP,
		usage:   "/banip <IPv4|玩家名> [原因]",
	},
	{
		name:    "/unbanip",
		command: minecraft.PardonIP,
		usage:   "/unbanip <IPv4>",
	},
	{
		name:    "/banlist",
		command: minecraft.BanList,
		usage:   "/banlist [players|ips]",
	},
	{
		name:    "/weather",
		command: minecraft.Weather,
		usage:   "/weather <clear|rain|thunder> [时长]",
	},
}

func registerGroupRCON(engine *zero.Engine, commands *minecraft.Commands, routes []rconRoute) {
	engine.OnMessage(zero.OnlyGroup, matchGroupRCON(routes)).Handle(func(ctx *zero.Ctx) {
		matched := ctx.State[rconMatchKey].(*rconMatch)
		if matched.hasNonText {
			handler.ReplyToGroup(ctx, "用法："+matched.route.usage)
			return
		}
		handler.RunRCON(ctx, commands, handler.RCONRequest{
			Command:   matched.route.command,
			Usage:     matched.route.usage,
			Arguments: matched.arguments,
			Role:      matched.role,
		})
	})
}

// matchGroupRCON 匹配完整的指令名，在鉴权前保留参数原文
func matchGroupRCON(routes []rconRoute) zero.Rule {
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
			if route.name == name {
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
