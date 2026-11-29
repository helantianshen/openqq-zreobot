package app

import (
	"github.com/helantianshen/openqq-zerobot/internal/config"
	"github.com/helantianshen/openqq-zerobot/internal/handler"
	"github.com/helantianshen/openqq-zerobot/internal/minecraft"

	zero "github.com/wdvxdr1123/ZeroBot"
)

// registerCommands 按权限分组注册群聊和私聊指令
func registerCommands(cfg config.Config, commands *minecraft.Commands) {
	allowSource := allowMessage(cfg)

	public := zero.New()
	admin := zero.New()
	public.UsePreHandler(allowSource)
	admin.UsePreHandler(allowSource)
	admin.UseMidHandler(requireAdmin)

	public.OnFullMatch("/ping").Handle(handler.Ping)
	admin.OnFullMatch("/ping-admin").Handle(handler.Ping)
	public.OnFullMatch("/list", zero.OnlyGroup).Handle(handler.List(commands))
	public.OnFullMatch("/servers").Handle(handler.Servers(commands))
	public.OnFullMatch("/help").Handle(handler.Help)
	admin.OnFullMatch("/help-admin").Handle(handler.HelpAdmin)
	registerRCON(public, commands, publicRCONRoutes)
	registerRCON(admin, commands, adminRCONRoutes)
}
