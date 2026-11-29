package app

import (
	"github.com/helantianshen/openqq-zerobot/internal/config"
	"github.com/helantianshen/openqq-zerobot/internal/handler"
	"github.com/helantianshen/openqq-zerobot/internal/minecraft"

	zero "github.com/wdvxdr1123/ZeroBot"
)

// registerCommands 按权限分组注册指令，/list 仅匹配群聊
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
}
