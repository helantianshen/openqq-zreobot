// 按 OneBot 消息 ID 引用触发指令的原消息
package handler

import (
	zero "github.com/wdvxdr1123/ZeroBot"
	"github.com/wdvxdr1123/ZeroBot/message"
)

// Reply 引用当前消息并发送文本
func Reply(ctx *zero.Ctx, text string) {
	sendReply(ctx, message.Text(text))
}

// ReplyToGroup 引用当前群消息并提及发起者
func ReplyToGroup(ctx *zero.Ctx, text string) {
	sendReply(ctx, message.At(ctx.Event.UserID), message.Text(" ", text))
}

func sendReply(ctx *zero.Ctx, content ...message.Segment) {
	segments := append(message.Message{message.Reply(ctx.Event.MessageID)}, content...)
	ctx.SendChain(segments...)
}
