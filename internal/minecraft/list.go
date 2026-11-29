package minecraft

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var listPattern = regexp.MustCompile(`^There are (\d+) of a max of (\d+) players online: ?(.*)$`)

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
	raw, err := executeRCON(server.Address, server.Password, "list", c.timeout)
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
	match := listPattern.FindStringSubmatch(strings.TrimSpace(raw))
	if match == nil {
		return OnlinePlayers{}, fmt.Errorf("无法解析 /list 响应")
	}
	online, err := strconv.Atoi(match[1])
	if err != nil {
		return OnlinePlayers{}, err
	}
	max, err := strconv.Atoi(match[2])
	if err != nil {
		return OnlinePlayers{}, err
	}
	var names []string
	if strings.TrimSpace(match[3]) != "" {
		for _, name := range strings.Split(match[3], ",") {
			name = strings.TrimSpace(name)
			if name != "" {
				names = append(names, name)
			}
		}
	}
	if online != len(names) {
		return OnlinePlayers{}, fmt.Errorf("在线人数与玩家列表不一致")
	}
	return OnlinePlayers{
		Online: online,
		Max:    max,
		Names:  names,
	}, nil
}
