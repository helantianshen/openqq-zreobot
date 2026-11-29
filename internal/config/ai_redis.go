// 校验群聊 Redis 缓冲设置
package config

import (
	"cmp"
	"errors"
	"net"
	"strconv"
	"strings"
	"time"
)

// ChatRedisConfig 保存群聊上下文限制，Address 留空时关闭 Redis 缓冲
type ChatRedisConfig struct {
	Address      string
	BufferLimit  int64
	Retention    time.Duration
	ContextLimit int64
}

type redisSettings struct {
	address      string
	bufferLimit  string
	retention    string
	contextLimit string
}

func parseChatRedis(settings redisSettings) (ChatRedisConfig, error) {
	address := strings.TrimSpace(settings.address)
	if address == "" {
		return ChatRedisConfig{}, nil
	}
	host, port, err := net.SplitHostPort(address)
	portNumber, portErr := strconv.ParseUint(port, 10, 16)
	if err != nil || host == "" || portErr != nil || portNumber == 0 {
		return ChatRedisConfig{}, errors.New("群聊 Redis 地址必须包含主机和有效端口")
	}
	buffer, ok := parsePositiveID(cmp.Or(strings.TrimSpace(settings.bufferLimit), "100"))
	if !ok {
		return ChatRedisConfig{}, errors.New("群聊 Redis 缓冲条数必须为正整数")
	}
	retention, err := time.ParseDuration(cmp.Or(strings.TrimSpace(settings.retention), "2h"))
	if err != nil || retention < time.Second {
		return ChatRedisConfig{}, errors.New("群聊 Redis 保留时长必须为至少 1s 的时长")
	}
	contextLimit, ok := parsePositiveID(cmp.Or(strings.TrimSpace(settings.contextLimit), "30"))
	if !ok || contextLimit > buffer {
		return ChatRedisConfig{}, errors.New("群聊上下文条数必须为正整数且不超过 Redis 缓冲条数")
	}
	return ChatRedisConfig{Address: address, BufferLimit: buffer, Retention: retention, ContextLimit: contextLimit}, nil
}
