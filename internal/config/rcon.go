package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net"
	"slices"
	"strconv"
	"strings"
	"time"
)

// RCONConfig 保存服务器、群绑定与私聊用户的服务器授权
type RCONConfig struct {
	Timeout            time.Duration
	Servers            map[string]RCONServer
	GroupServers       map[int64]string
	PrivateUserServers map[int64][]string
}

// RCONServer 保存服务器地址和凭据，地址格式为主机和端口
type RCONServer struct {
	Address  string `json:"address"`
	Password string `json:"password"`
}

// encodeRCONSection 将 Viper 读取的 YAML 转成 JSON，供两种配置来源共用校验
func encodeRCONSection(section any) ([]byte, error) {
	data, err := json.Marshal(section)
	if err != nil {
		return nil, errors.New("rcon 配置格式错误")
	}
	return data, nil
}

func parseRCONConfig(data []byte, allowedPrivateIDs map[int64]struct{}) (RCONConfig, error) {
	var raw struct {
		Timeout            string                `json:"timeout"`
		Servers            map[string]RCONServer `json:"servers"`
		GroupServers       map[string]string     `json:"group_servers"`
		PrivateUserServers map[string][]string   `json:"private_user_servers"`
	}

	if len(data) > 0 {
		if err := json.Unmarshal(data, &raw); err != nil {
			return RCONConfig{}, errors.New("rcon 或 RCON_CONFIG 格式错误")
		}
	}

	cfg := RCONConfig{
		Timeout:            3 * time.Second,
		Servers:            raw.Servers,
		GroupServers:       make(map[int64]string, len(raw.GroupServers)),
		PrivateUserServers: make(map[int64][]string, len(raw.PrivateUserServers)),
	}
	if raw.Timeout != "" {
		timeout, err := time.ParseDuration(raw.Timeout)
		if err != nil || timeout <= 0 {
			return RCONConfig{}, errors.New("rcon.timeout 必须是正的时间长度，例如 3s")
		}
		cfg.Timeout = timeout
	}

	for name, server := range cfg.Servers {
		if strings.TrimSpace(name) == "" {
			return RCONConfig{}, errors.New("rcon.servers 的服务器标识不能为空")
		}
		host, port, err := net.SplitHostPort(server.Address)
		portNumber, portErr := strconv.ParseUint(port, 10, 16)
		if err != nil || strings.TrimSpace(host) == "" || portErr != nil || portNumber == 0 {
			return RCONConfig{}, fmt.Errorf(
				"rcon.servers.%s.address 必须使用主机:端口格式",
				name,
			)
		}
		if server.Password == "" {
			return RCONConfig{}, fmt.Errorf("rcon.servers.%s.password 不能为空", name)
		}
	}

	for group, server := range raw.GroupServers {
		id, ok := parsePositiveID(group)
		if !ok {
			return RCONConfig{}, errors.New("rcon.group_servers 的键必须是正整数群号")
		}
		if _, exists := cfg.GroupServers[id]; exists {
			return RCONConfig{}, fmt.Errorf("rcon.group_servers 中群 %d 重复绑定", id)
		}
		if _, ok := cfg.Servers[server]; !ok {
			return RCONConfig{}, fmt.Errorf("rcon.group_servers 中群 %d 引用了未配置的服务器", id)
		}
		cfg.GroupServers[id] = server
	}

	allServerIDs := slices.Sorted(maps.Keys(cfg.Servers))
	for user, serverIDs := range raw.PrivateUserServers {
		id, ok := parsePositiveID(user)
		if !ok {
			return RCONConfig{}, errors.New("rcon.private_user_servers 的键必须是正整数 QQ 号")
		}
		if _, allowed := allowedPrivateIDs[id]; !allowed {
			return RCONConfig{}, fmt.Errorf("rcon.private_user_servers 中 QQ %d 不在私聊白名单", id)
		}
		if _, exists := cfg.PrivateUserServers[id]; exists {
			return RCONConfig{}, fmt.Errorf("rcon.private_user_servers 中 QQ %d 重复配置", id)
		}
		if len(serverIDs) == 1 && serverIDs[0] == "*" {
			cfg.PrivateUserServers[id] = allServerIDs
			continue
		}
		for _, serverID := range serverIDs {
			if serverID == "*" {
				return RCONConfig{}, fmt.Errorf("rcon.private_user_servers 中 QQ %d 的 * 必须单独使用", id)
			}
			if _, exists := cfg.Servers[serverID]; !exists {
				return RCONConfig{}, fmt.Errorf("rcon.private_user_servers 中 QQ %d 引用了未配置的服务器 %q", id, serverID)
			}
		}
		slices.Sort(serverIDs)
		cfg.PrivateUserServers[id] = slices.Compact(serverIDs)
	}
	return cfg, nil
}
