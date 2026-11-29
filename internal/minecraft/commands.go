// Package minecraft 提供 Minecraft 只读命令
package minecraft

import (
	"errors"
	"time"

	"github.com/helantianshen/openqq-zerobot/internal/config"
)

// ErrNotConfigured 表示当前群没有绑定 RCON 服务器
var ErrNotConfigured = errors.New("未配置 RCON")

// Commands 持有群服映射和执行 Minecraft 命令所需的配置
type Commands struct {
	servers      map[string]config.RCONServer
	groupServers map[int64]string
	timeout      time.Duration
}

// NewCommands 创建按群查询 Minecraft 服务器的命令处理器
func NewCommands(cfg config.RCONConfig) *Commands {
	return &Commands{
		servers:      cfg.Servers,
		groupServers: cfg.GroupServers,
		timeout:      cfg.Timeout,
	}
}
