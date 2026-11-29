// 解释原版玩家管理和天气命令的回包
package minecraft

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

var errUnexpectedReply = errors.New("无法识别 Minecraft 命令回包")

func kickReply(args commandArguments, raw string) (commandReply, error) {
	switch {
	case strings.HasPrefix(raw, "Kicked "):
		text := fmt.Sprintf("已踢出玩家 %s", args.target)
		if args.option != "" {
			text += "，原因：" + args.option
		}
		return commandReply{
			text:    text,
			outcome: "已踢出",
		}, nil
	case strings.HasPrefix(raw, "No player was found"):
		return commandReply{
			text:    "该玩家当前不在线",
			outcome: "玩家不在线",
		}, nil
	default:
		return commandReply{}, errUnexpectedReply
	}
}

func banReply(args commandArguments, raw string) (commandReply, error) {
	switch {
	case strings.HasPrefix(raw, "Banned "):
		return commandReply{
			text:    "已封禁玩家 " + args.target,
			outcome: "已封禁",
		}, nil
	case strings.HasPrefix(raw, "Nothing changed. The player is already banned"):
		return commandReply{
			text:    "该玩家已在封禁名单中",
			outcome: "已经封禁",
		}, nil
	case strings.HasPrefix(raw, "No player was found"),
		strings.HasPrefix(raw, "That player does not exist"):
		return commandReply{
			text:    "找不到该玩家",
			outcome: "找不到玩家",
		}, nil
	default:
		return commandReply{}, errUnexpectedReply
	}
}

func pardonReply(args commandArguments, raw string) (commandReply, error) {
	switch {
	case strings.HasPrefix(raw, "Unbanned "):
		return commandReply{
			text:    "已解封玩家 " + args.target,
			outcome: "已解封",
		}, nil
	case strings.HasPrefix(raw, "Nothing changed. The player isn't banned"):
		return commandReply{
			text:    "该玩家未被封禁",
			outcome: "玩家未被封禁",
		}, nil
	case strings.HasPrefix(raw, "No player was found"),
		strings.HasPrefix(raw, "That player does not exist"):
		return commandReply{
			text:    "找不到该玩家",
			outcome: "找不到玩家",
		}, nil
	default:
		return commandReply{}, errUnexpectedReply
	}
}

func banIPReply(args commandArguments, raw string) (commandReply, error) {
	switch {
	case strings.HasPrefix(raw, "Banned IP "):
		return commandReply{
			text:    "已封禁 " + args.target + " 对应的 IP",
			outcome: "已封禁",
		}, nil
	case strings.HasPrefix(raw, "Nothing changed. That IP is already banned"):
		return commandReply{
			text:    "该 IP 已在封禁名单中",
			outcome: "已经封禁",
		}, nil
	case strings.HasPrefix(raw, "Invalid IP address or unknown player"):
		return commandReply{
			text:    "找不到该在线玩家或服务器不接受该 IP",
			outcome: "目标无效",
		}, nil
	default:
		return commandReply{}, errUnexpectedReply
	}
}

func pardonIPReply(args commandArguments, raw string) (commandReply, error) {
	switch {
	case strings.HasPrefix(raw, "Unbanned IP "):
		return commandReply{
			text:    "已解封 IP " + args.target,
			outcome: "已解封",
		}, nil
	case strings.HasPrefix(raw, "Nothing changed. That IP isn't banned"):
		return commandReply{
			text:    "该 IP 未被封禁",
			outcome: "IP 未被封禁",
		}, nil
	case strings.HasPrefix(raw, "Invalid IP address"):
		return commandReply{
			text:    "服务器不接受该 IP",
			outcome: "目标无效",
		}, nil
	default:
		return commandReply{}, errUnexpectedReply
	}
}

var banListHeader = regexp.MustCompile(`^There are ([0-9]+) ban\(s\):`)

func banListReply(_ commandArguments, raw string) (commandReply, error) {
	if raw == "There are no bans" {
		return commandReply{text: "当前无封禁记录"}, nil
	}
	header := banListHeader.FindStringSubmatch(raw)
	if header == nil {
		return commandReply{}, errUnexpectedReply
	}
	count, err := strconv.Atoi(header[1])
	if err != nil {
		return commandReply{}, fmt.Errorf("解析封禁条数：%w", err)
	}

	body := strings.TrimSpace(raw[len(header[0]):])
	if count == 0 {
		return commandReply{text: "当前无封禁记录"}, nil
	}
	if body == "" {
		return commandReply{}, errUnexpectedReply
	}

	var entries []string
	for line := range strings.SplitSeq(body, "\n") {
		entry, _, ok := strings.Cut(strings.TrimSpace(line), " was banned by ")
		if !ok || entry == "" {
			continue
		}
		entries = append(entries, entry)
	}

	title := fmt.Sprintf("封禁记录（共 %d 条）", count)
	// 原版 RCON 会直接拼接反馈，原因文本也可以包含分隔词
	if len(entries) != count {
		return commandReply{text: title + "\n" + clipBanList(body)}, nil
	}

	shown := min(count, 10)
	text := title + "\n• " + strings.Join(entries[:shown], "\n• ")
	if shown < count {
		text += fmt.Sprintf("\n其余 %d 条未显示", count-shown)
	}
	return commandReply{text: text}, nil
}

func clipBanList(text string) string {
	const limit = 600
	if utf8.RuneCountInString(text) <= limit {
		return text
	}
	runes := []rune(text)
	return string(runes[:limit]) + "\n其余内容已省略"
}

func weatherReply(args commandArguments, raw string) (commandReply, error) {
	var expected, label string
	switch args.target {
	case "clear":
		expected, label = "Set the weather to clear", "晴天"
	case "rain":
		expected, label = "Set the weather to rain", "下雨"
	case "thunder":
		expected, label = "Set the weather to rain & thunder", "雷暴"
	}
	if strings.TrimSuffix(raw, ".") != expected {
		return commandReply{}, errUnexpectedReply
	}
	text := "天气已切换为" + label
	if args.option != "" {
		text += "，持续 " + args.option + " ticks"
	}
	return commandReply{text: text, outcome: "天气已切换"}, nil
}
