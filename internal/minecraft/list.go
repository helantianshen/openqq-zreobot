package minecraft

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var listResponsePattern = regexp.MustCompile(`^There are (\d+) of a max of (\d+) players online: ?(.*)$`)

// OnlinePlayers 是 /list 命令解析后的在线玩家信息
type OnlinePlayers struct {
	Online int
	Max    int
	Names  []string
}

// ListPlayers 查询当前群绑定服务器的在线人数和玩家名单
func (c *Commands) ListPlayers(groupID int64) (OnlinePlayers, error) {
	serverID, ok := c.groupServers[groupID]
	if !ok {
		return OnlinePlayers{}, ErrNotConfigured
	}
	server := c.servers[serverID]
	raw, err := executeRCON(
		server.Address,
		server.Password,
		"list",
		c.timeout,
	)
	if err != nil {
		return OnlinePlayers{}, fmt.Errorf("服务器 %s：%w", serverID, err)
	}
	players, err := parseList(raw)
	if err != nil {
		return OnlinePlayers{}, fmt.Errorf("服务器 %s：%w", serverID, err)
	}
	return players, nil
}

func parseList(raw string) (OnlinePlayers, error) {
	match := listResponsePattern.FindStringSubmatch(strings.TrimSpace(raw))
	if match == nil {
		return OnlinePlayers{}, errors.New("无法解析 /list 响应")
	}
	online, err := strconv.Atoi(match[1])
	if err != nil {
		return OnlinePlayers{}, err
	}
	capacity, err := strconv.Atoi(match[2])
	if err != nil {
		return OnlinePlayers{}, err
	}
	var names []string
	for part := range strings.SplitSeq(match[3], ",") {
		if name := strings.TrimSpace(part); name != "" {
			names = append(names, name)
		}
	}
	if online != len(names) {
		return OnlinePlayers{}, errors.New("在线人数与玩家列表不一致")
	}
	return OnlinePlayers{
		Online: online,
		Max:    capacity,
		Names:  names,
	}, nil
}
