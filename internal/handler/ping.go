// Package handler 处理机器人收到的消息指令
package handler

import zero "github.com/wdvxdr1123/ZeroBot"

// Ping 回复 pong，供调用方验证消息链路
func Ping(ctx *zero.Ctx) {
	Reply(ctx, "pong")
}
