// 普通指令和管理指令的固定帮助文案
package handler

import zero "github.com/wdvxdr1123/ZeroBot"

const publicHelp = `普通指令
/help — 查看普通指令用法
/ping — 检查机器人是否在线
/servers — 查看服务器标识
/list — 查询当前服务器的在线人数和玩家名单
/tps — 查询服务器的 TPS、MSPT 和运行状态`

const adminHelp = `管理指令
/help-admin — 查看管理指令用法
/ping-admin — 检查管理指令权限
/kick <玩家名> [原因] — 踢出在线玩家
/ban <玩家名> [原因] — 封禁玩家
/unban <玩家名> — 解除玩家封禁
/banip <IPv4|玩家名> [原因] — 封禁 IP 或在线玩家的 IP
/unbanip <IPv4> — 解除 IP 封禁
/banlist [players|ips] — 查看全部、玩家或 IP 封禁记录
/weather <clear|rain|thunder> [时长] — 切换天气。支持晴、雨、雷暴，时长可用 ticks、秒（s）或分钟（m）
尖括号内必填，方括号内可选`

const privateSelectionHelp = `

私聊可查询或管理获授权的服务器。只有一台时可以直接执行，有多台时请用 /servers 查看标识，再将 --server <服务器标识> 放在指令名后。`

// Help 回复固定的普通指令用法
func Help(ctx *zero.Ctx) {
	if zero.OnlyPrivate(ctx) {
		Reply(ctx, publicHelp+privateSelectionHelp+"\n例如 /list --server survival")
		return
	}
	Reply(ctx, publicHelp)
}

// HelpAdmin 回复固定的管理指令用法
func HelpAdmin(ctx *zero.Ctx) {
	if zero.OnlyPrivate(ctx) {
		Reply(ctx, adminHelp+privateSelectionHelp+"\n例如 /kick --server survival Steve 请重连")
		return
	}
	Reply(ctx, adminHelp)
}
