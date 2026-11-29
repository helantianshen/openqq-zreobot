// RCON 指令的参数拆分、校验和规范化
package minecraft

import (
	"net/netip"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

type argumentParser func(string) (commandArguments, bool)

type commandArguments struct {
	target string
	option string
}

func noArguments(raw string) (commandArguments, bool) {
	return commandArguments{}, strings.TrimSpace(raw) == ""
}

// commandWord 只按横向空白拆分参数，避免把换行后的内容当成新的目标
func commandWord(raw string) (word, rest string) {
	raw = strings.TrimLeft(raw, " \t")
	if boundary := strings.IndexAny(raw, " \t"); boundary >= 0 {
		return raw[:boundary], strings.TrimLeft(raw[boundary:], " \t")
	}
	return raw, ""
}

var playerNamePattern = regexp.MustCompile(`^[A-Za-z0-9_]{3,16}$`)

func playerTarget(value string) (string, bool) {
	return value, playerNamePattern.MatchString(value)
}

func ipTarget(value string) (string, bool) {
	address, err := netip.ParseAddr(value)
	if err != nil || !address.Is4() {
		return "", false
	}
	return address.String(), true
}

func playerOrIPTarget(value string) (string, bool) {
	if ip, ok := ipTarget(value); ok {
		return ip, true
	}
	return playerTarget(value)
}

func requiredTarget(parseTarget func(string) (string, bool), allowReason bool) argumentParser {
	return func(raw string) (commandArguments, bool) {
		word, rest := commandWord(raw)
		target, ok := parseTarget(word)
		if !ok {
			return commandArguments{}, false
		}
		if !allowReason {
			return commandArguments{target: target}, rest == ""
		}
		reason := cleanReason(rest)
		if utf8.RuneCountInString(reason) > 100 {
			return commandArguments{}, false
		}
		return commandArguments{
			target: target,
			option: reason,
		}, true
	}
}

// cleanReason 将控制字符转为空白，避免清洗时把相邻文字拼到一起
func cleanReason(reason string) string {
	reason = strings.Map(func(r rune) rune {
		if r < ' ' || r == 127 {
			return ' '
		}
		return r
	}, reason)
	return strings.Join(strings.Fields(reason), " ")
}

func banListArguments(raw string) (commandArguments, bool) {
	switch scope := strings.Trim(raw, " \t"); scope {
	case "", "players", "ips":
		return commandArguments{target: scope}, true
	default:
		return commandArguments{}, false
	}
}

func weatherArguments(raw string) (commandArguments, bool) {
	weather, duration := commandWord(raw)
	switch weather {
	case "clear", "晴", "晴天":
		weather = "clear"
	case "rain", "雨", "下雨":
		weather = "rain"
	case "thunder", "雷", "雷暴":
		weather = "thunder"
	default:
		return commandArguments{}, false
	}

	if duration == "" {
		return commandArguments{target: weather}, true
	}
	ticks, ok := weatherTicks(strings.TrimRight(duration, " \t"))
	return commandArguments{
		target: weather,
		option: ticks,
	}, ok
}

var weatherDurationPattern = regexp.MustCompile(`^[1-9][0-9]{0,6}[sm]?$`)

func weatherTicks(duration string) (string, bool) {
	if !weatherDurationPattern.MatchString(duration) {
		return "", false
	}
	multiplier := uint64(1)
	if seconds, ok := strings.CutSuffix(duration, "s"); ok {
		duration = seconds
		multiplier = 20
	} else if minutes, ok := strings.CutSuffix(duration, "m"); ok {
		duration = minutes
		multiplier = 1200
	}
	count, err := strconv.ParseUint(duration, 10, 32)
	if err != nil || count*multiplier > 1_000_000 {
		return "", false
	}
	return strconv.FormatUint(count*multiplier, 10), true
}
