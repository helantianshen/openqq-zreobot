// 缓存群内消息并处理带上下文的文字和图片提问
package handler

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"sync"

	"github.com/helantianshen/openqq-zerobot/internal/chatcontext"
	"github.com/helantianshen/openqq-zerobot/internal/letta"

	zero "github.com/wdvxdr1123/ZeroBot"
	"github.com/wdvxdr1123/ZeroBot/message"
)

// GroupChat 处理当前群的消息，提及或回复机器人时带上近期前文
func GroupChat(client *letta.Client, history *chatcontext.Store) zero.Handler {
	var answerMu sync.Mutex
	return func(ctx *zero.Ctx) {
		event := ctx.Event
		if event.UserID == event.SelfID {
			return
		}
		input := parseChatInput(event.Message, event.SelfID)
		if input.text == "" && len(input.files) == 0 && input.replyID == 0 {
			return
		}
		request := context.Background()
		msg := incomingChatMessage(event, input)
		quote := findChatQuote(request, ctx, history, input.replyID)
		if !input.mentioned && (quote == nil || quote.UserID != event.SelfID) {
			appendChatMessage(request, history, event.GroupID, msg)
			return
		}

		// 串行执行同群问答，防止下一次调用读到尚未推进的消费位置
		if !answerMu.TryLock() {
			appendChatMessage(request, history, event.GroupID, msg)
			Reply(ctx, "我还在回答上一条问题，请稍后再试。")
			return
		}
		defer answerMu.Unlock()
		position := appendChatMessage(request, history, event.GroupID, msg)

		files := input.files
		if len(files) == 0 && quote != nil && quote.ImageFile != "" {
			files = []string{quote.ImageFile}
		}
		if len(files) > 1 {
			Reply(ctx, "请在一条消息中发送一张图片。")
			return
		}

		question := input.text
		var images []letta.Image
		if len(files) == 1 {
			image, err := groupImage(ctx, files[0])
			if err != nil {
				slog.Warn("读取群聊图片失败", "group_id", event.GroupID, "error", err)
				Reply(ctx, "图片读取失败，请发送一张不超过 16 MiB 的 PNG、JPEG 或 WebP 图片。")
				return
			}
			images = []letta.Image{image}
			question = cmp.Or(question, "请描述这张图片。")
		}
		if question == "" {
			return
		}

		var recent []chatcontext.Message
		if position != "" {
			var err error
			recent, err = history.Before(request, position)
			if err != nil {
				slog.Warn("读取群聊上下文失败", "group_id", event.GroupID, "error", err)
				position = ""
			}
		}

		answer, err := client.Ask(questionWithContext(question, recent, quote), images...)
		switch {
		case errors.Is(err, letta.ErrBusy):
			Reply(ctx, "我还在回答上一条问题，请稍后再试。")
		case err != nil:
			slog.Warn("Letta 群问答失败", "group_id", event.GroupID, "error", err)
			Reply(ctx, "暂时无法回答，请稍后再试。")
		default:
			if position != "" {
				if err := history.MarkRead(request, position); err != nil {
					slog.Warn("更新群聊消费位置失败", "group_id", event.GroupID, "error", err)
				}
			}
			Reply(ctx, answer)
		}
	}
}

type chatInput struct {
	text      string
	files     []string
	mentioned bool
	replyID   int64
}

// parseChatInput 提取文字、提及、引用和图片标识，跳过走指令路由的消息
func parseChatInput(segments message.Message, botID int64) chatInput {
	self := strconv.FormatInt(botID, 10)
	var input chatInput
	var text strings.Builder
	for _, segment := range segments {
		switch segment.Type {
		case "at":
			if segment.Data["qq"] == self {
				input.mentioned = true
			}
		case "text":
			text.WriteString(segment.Data["text"])
		case "image":
			input.files = append(input.files, segment.Data["file"])
		case "reply":
			if id, err := strconv.ParseInt(segment.Data["id"], 10, 64); err == nil {
				input.replyID = id
			}
		}
	}

	input.text = strings.TrimSpace(text.String())
	if strings.HasPrefix(input.text, "/") {
		return chatInput{}
	}
	return input
}
