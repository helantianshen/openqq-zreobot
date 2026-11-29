// 解析私聊选服参数并按会话查找可访问的服务器
package minecraft

import (
	"errors"
	"slices"
	"strconv"
	"strings"
)

// ErrServerRequired 表示私聊有多台授权服务器，需要显式选服
var ErrServerRequired = errors.New("请选择服务器")

// ErrServerDenied 表示请求的服务器不在用户授权范围内
var ErrServerDenied = errors.New("无法访问该服务器")

// ServerIDs 返回当前会话可以访问的服务器标识
func (c *Commands) ServerIDs(call Invocation) []string {
	if call.GroupID == 0 {
		return slices.Clone(c.privateUserServers[call.UserID])
	}
	if serverID, ok := c.groupServers[call.GroupID]; ok {
		return []string{serverID}
	}
	return nil
}

func (c *Commands) selectServer(call Invocation, requested string) (string, error) {
	if call.GroupID != 0 {
		if serverID, ok := c.groupServers[call.GroupID]; ok {
			return serverID, nil
		}
		return "", ErrNotConfigured
	}

	allowed := c.privateUserServers[call.UserID]
	if requested != "" {
		if slices.Contains(allowed, requested) {
			return requested, nil
		}
		return "", ErrServerDenied
	}
	switch len(allowed) {
	case 0:
		return "", ErrNotConfigured
	case 1:
		return allowed[0], nil
	default:
		return "", ErrServerRequired
	}
}

// privateServerOption 只解析开头的 --server，保留后续原因等参数的原文
func privateServerOption(raw string) (serverID, arguments string, ok bool) {
	word, rest := commandWord(raw)
	if word != "--server" {
		return "", raw, true
	}
	if !strings.HasPrefix(rest, `"`) {
		serverID, arguments = commandWord(rest)
		return serverID, arguments, serverID != ""
	}

	quoted, err := strconv.QuotedPrefix(rest)
	if err != nil {
		return "", "", false
	}
	serverID, err = strconv.Unquote(quoted)
	suffix := rest[len(quoted):]
	arguments = strings.TrimLeft(suffix, " \t")
	if err != nil || serverID == "" || (suffix != "" && arguments == suffix) {
		return "", "", false
	}
	return serverID, arguments, true
}
