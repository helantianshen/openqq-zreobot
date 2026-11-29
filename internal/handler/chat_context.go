// 整理群聊前文和引用，保留图片标识供识图时按需读取
package handler

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/helantianshen/openqq-zerobot/internal/chatcontext"

	zero "github.com/wdvxdr1123/ZeroBot"
	"github.com/wdvxdr1123/ZeroBot/message"
)

func incomingChatMessage(event *zero.Event, input chatInput) chatcontext.Message {
	author := strconv.FormatInt(event.UserID, 10)
	if event.Sender != nil {
		author = cmp.Or(event.Sender.Card, event.Sender.NickName, author)
	}
	id, _ := event.MessageID.(int64)
	return input.summary(id, event.UserID, author)
}

func (input chatInput) summary(id, userID int64, author string) chatcontext.Message {
	msg := chatcontext.Message{ID: id, UserID: userID, Author: author, Text: input.text}
	if len(input.files) > 0 {
		msg.Text = strings.TrimSpace(msg.Text + " [图片]")
	}
	if len(input.files) == 1 {
		msg.ImageFile = input.files[0]
	}
	return msg
}

// appendChatMessage 在成功写入时返回本次问题在流中的位置
func appendChatMessage(ctx context.Context, history *chatcontext.Store, groupID int64, msg chatcontext.Message) string {
	if history == nil || msg.ID == 0 || msg.Text == "" {
		return ""
	}
	position, err := history.Append(ctx, msg)
	if err != nil {
		slog.Warn("缓存群聊消息失败", "group_id", groupID, "error", err)
	}
	return position
}

// findChatQuote 优先读取缓存，缓存未命中时用 OneBot 查原消息并校验群号
func findChatQuote(ctx context.Context, eventCtx *zero.Ctx, history *chatcontext.Store, id int64) *chatcontext.Message {
	if id == 0 {
		return nil
	}
	event := eventCtx.Event
	if history != nil {
		quoted, err := history.Find(ctx, id)
		if err != nil {
			slog.Warn("读取群聊引用失败", "group_id", event.GroupID, "error", err)
		}
		if quoted != nil {
			return quoted
		}
	}
	response := eventCtx.CallAction("get_msg", zero.Params{"message_id": id})
	data := response.Data
	if response.Status != "ok" || data.Get("message_type").String() != "group" || data.Get("group_id").Int() != event.GroupID {
		return nil
	}
	userID := data.Get("user_id").Int()
	author := cmp.Or(data.Get("sender.card").String(), data.Get("sender.nickname").String(), strconv.FormatInt(userID, 10))
	segments := message.ParseMessage([]byte(data.Get("message").Raw))
	quoted := parseChatInput(segments, event.SelfID).summary(id, userID, author)
	return &quoted
}

// questionWithContext 标记本次问题并在引用已在前文时去掉重复内容
func questionWithContext(question string, recent []chatcontext.Message, quote *chatcontext.Message) string {
	if len(recent) == 0 && (quote == nil || quote.Text == "") {
		return question
	}
	var prompt strings.Builder
	if len(recent) > 0 {
		prompt.WriteString("近期群聊前文：\n")
		for _, msg := range recent {
			if quote == nil || quote.ID != msg.ID {
				fmt.Fprintf(&prompt, "%s：%s\n", msg.Author, msg.Text)
			}
		}
	}
	if quote != nil && quote.Text != "" {
		fmt.Fprintf(&prompt, "本次引用消息：%s：%s\n", quote.Author, quote.Text)
	}
	prompt.WriteString("本次提问：\n")
	prompt.WriteString(question)
	return prompt.String()
}
