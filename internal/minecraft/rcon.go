package minecraft

import (
	"fmt"
	"net"
	"os"
	"time"

	rcon "github.com/discohaus/go-rcon/pkg/rcon"
)

// executeRCON 让拨号、认证和命令读取共享同一个截止时间
func executeRCON(address, password, command string, timeout time.Duration) (string, error) {
	deadline := time.Now().Add(timeout)
	dialer := net.Dialer{Deadline: deadline}
	conn, err := dialer.Dial("tcp", address)
	if err != nil {
		return "", fmt.Errorf("连接 RCON 失败：%w", err)
	}
	// 原始连接由调用方关闭，库可能已在认证或命令失败时关闭连接
	defer conn.Close()

	if err := conn.SetDeadline(deadline); err != nil {
		return "", fmt.Errorf("设置 RCON 超时失败：%w", err)
	}
	client, err := rcon.NewConn(conn, password, rcon.CharSetUTF8)
	if err != nil {
		return "", fmt.Errorf("RCON 认证失败：%w", err)
	}
	result, err := client.SendCommand(command)
	if err != nil {
		return "", fmt.Errorf("执行 RCON 命令失败：%w", err)
	}
	// 库在读取超时时可能返回已收到的部分响应，因此要检查截止时间
	if time.Now().After(deadline) {
		return "", fmt.Errorf("读取 RCON 命令结果：%w", os.ErrDeadlineExceeded)
	}
	return result, nil
}
