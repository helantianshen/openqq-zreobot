// Package minecraft 提供按群绑定或私聊授权路由的 Minecraft 指令
package minecraft

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/helantianshen/openqq-zerobot/internal/config"
)

// ErrNotConfigured 表示当前会话没有可用的 RCON 服务器
var ErrNotConfigured = errors.New("未配置 RCON")

// Commands 持有服务器、群绑定与私聊授权
type Commands struct {
	servers            map[string]config.RCONServer
	groupServers       map[int64]string
	privateUserServers map[int64][]string
	timeout            time.Duration
}

// NewCommands 创建 Minecraft 命令处理器
func NewCommands(cfg config.RCONConfig) *Commands {
	return &Commands{
		servers:            cfg.Servers,
		groupServers:       cfg.GroupServers,
		privateUserServers: cfg.PrivateUserServers,
		timeout:            cfg.Timeout,
	}
}

// Command 标识机器人允许执行的 Minecraft 命令
type Command string

const (
	List      Command = "list"
	TickQuery Command = "tick query"
	Kick      Command = "kick"
	Ban       Command = "ban"
	Pardon    Command = "pardon"
	BanIP     Command = "ban-ip"
	PardonIP  Command = "pardon-ip"
	BanList   Command = "banlist"
	Weather   Command = "weather"
)

// ErrInvalidArguments 表示输入不符合指令的参数规则
var ErrInvalidArguments = errors.New("指令参数无效")

// ErrTickQueryUnsupported 表示服务端未识别 tick query
var ErrTickQueryUnsupported = errors.New("服务端不支持 tick query")

// ErrTickQueryResponse 表示服务端的性能数据无法解析
var ErrTickQueryResponse = errors.New("无法解析服务端性能数据")

// Invocation 保存已通过 QQ 路由鉴权的指令上下文
type Invocation struct {
	GroupID   int64 // 私聊时为零
	UserID    int64
	Role      string
	Arguments string
}

// CommandResult 保存执行指令的服务器标识与回复
type CommandResult struct {
	ServerID string
	Text     string
}

type commandReply struct {
	text    string
	outcome string
}

type commandSpec struct {
	parseArgs argumentParser
	parse     func(commandArguments, string) (commandReply, error)
	writes    bool
}

var commandSpecs = map[Command]commandSpec{
	List: {
		parseArgs: noArguments,
		parse:     listReply,
	},
	TickQuery: {
		parseArgs: noArguments,
		parse:     tickReply,
	},
	Kick: {
		parseArgs: requiredTarget(playerTarget, true),
		parse:     kickReply,
		writes:    true,
	},
	Ban: {
		parseArgs: requiredTarget(playerTarget, true),
		parse:     banReply,
		writes:    true,
	},
	Pardon: {
		parseArgs: requiredTarget(playerTarget, false),
		parse:     pardonReply,
		writes:    true,
	},
	BanIP: {
		parseArgs: requiredTarget(playerOrIPTarget, true),
		parse:     banIPReply,
		writes:    true,
	},
	PardonIP: {
		parseArgs: requiredTarget(ipTarget, false),
		parse:     pardonIPReply,
		writes:    true,
	},
	BanList: {
		parseArgs: banListArguments,
		parse:     banListReply,
	},
	Weather: {
		parseArgs: weatherArguments,
		parse:     weatherReply,
		writes:    true,
	},
}

// Writes 报告该命令是否会改变 Minecraft 服务器状态
func (command Command) Writes() bool {
	return commandSpecs[command].writes
}

// Run 校验选服与命令参数后执行固定命令
func (c *Commands) Run(command Command, call Invocation) (CommandResult, error) {
	spec, ok := commandSpecs[command]
	if !ok {
		return CommandResult{}, ErrInvalidArguments
	}
	requested, arguments := "", call.Arguments
	if call.GroupID == 0 {
		requested, arguments, ok = privateServerOption(arguments)
		if !ok {
			return CommandResult{}, ErrInvalidArguments
		}
	}
	args, ok := spec.parseArgs(arguments)
	if !ok {
		return CommandResult{}, ErrInvalidArguments
	}
	serverID, err := c.selectServer(call, requested)
	if err != nil {
		return CommandResult{}, err
	}

	consoleCommand := string(command)
	if args.target != "" {
		consoleCommand += " " + args.target
	}
	if args.option != "" {
		consoleCommand += " " + args.option
	}

	raw, err := c.execute(serverID, consoleCommand)
	var reply commandReply
	if err == nil {
		reply, err = spec.parse(args, strings.TrimSpace(raw))
	}
	if spec.writes {
		auditWrite(command, call, serverID, args, reply, err)
	}
	if err != nil {
		return CommandResult{ServerID: serverID}, fmt.Errorf("服务器 %s：%w", serverID, err)
	}
	return CommandResult{
		ServerID: serverID,
		Text:     reply.text,
	}, nil
}

func (c *Commands) execute(serverID, command string) (string, error) {
	server := c.servers[serverID]
	return executeRCON(
		server.Address,
		server.Password,
		command,
		c.timeout,
	)
}

// auditWrite 记录每次写请求，原因文本在日志中省略
func auditWrite(
	command Command,
	call Invocation,
	serverID string,
	args commandArguments,
	reply commandReply,
	err error,
) {
	auditCommand := string(command) + " " + args.target
	if args.option != "" {
		if command == Weather {
			auditCommand += " " + args.option
		} else {
			auditCommand += " [原因已省略]"
		}
	}

	outcome := reply.outcome
	if err != nil {
		outcome = "结果未确认"
	}
	source := "group"
	if call.GroupID == 0 {
		source = "private"
	}
	slog.Info("Minecraft 管理指令",
		"source", source,
		"group_id", call.GroupID,
		"user_id", call.UserID,
		"role", call.Role,
		"server", serverID,
		"command", auditCommand,
		"outcome", outcome,
		"error", err,
	)
}
