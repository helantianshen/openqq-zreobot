package minecraft

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var listResponsePattern = regexp.MustCompile(`^There are (\d+) of a max of (\d+) players online: ?(.*)$`)

type onlinePlayers struct {
	online int
	max    int
	names  []string
}

func listReply(_ commandArguments, raw string) (commandReply, error) {
	players, err := parseList(raw)
	if err != nil {
		return commandReply{}, err
	}
	if players.online == 0 {
		return commandReply{text: fmt.Sprintf("当前无人在线（0/%d）", players.max)}, nil
	}
	text := fmt.Sprintf(
		"当前在线 %d/%d 人：%s",
		players.online,
		players.max,
		strings.Join(players.names, "、"),
	)
	return commandReply{text: text}, nil
}

func parseList(raw string) (onlinePlayers, error) {
	match := listResponsePattern.FindStringSubmatch(strings.TrimSpace(raw))
	if match == nil {
		return onlinePlayers{}, errors.New("无法解析 /list 响应")
	}
	online, err := strconv.Atoi(match[1])
	if err != nil {
		return onlinePlayers{}, err
	}
	capacity, err := strconv.Atoi(match[2])
	if err != nil {
		return onlinePlayers{}, err
	}
	var names []string
	for part := range strings.SplitSeq(match[3], ",") {
		if name := strings.TrimSpace(part); name != "" {
			names = append(names, name)
		}
	}
	if online != len(names) {
		return onlinePlayers{}, errors.New("在线人数与玩家列表不一致")
	}
	return onlinePlayers{
		online: online,
		max:    capacity,
		names:  names,
	}, nil
}
