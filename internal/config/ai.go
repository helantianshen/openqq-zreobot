// 校验单个群的 Letta 问答配置
package config

import (
	"errors"
	"net/url"
	"strings"
	"uuid"
)

// AIConfig 保存群号和对应 Agent 的消息接口，群号为零时关闭群问答
type AIConfig struct {
	GroupID    int64
	MessageURL string
	Redis      ChatRedisConfig
}

type aiSettings struct {
	groupID string
	baseURL string
	agentID string
	redis   redisSettings
}

func parseAIConfig(settings aiSettings, allowedGroups map[int64]struct{}) (AIConfig, error) {
	settings.groupID = strings.TrimSpace(settings.groupID)
	settings.baseURL = strings.TrimSpace(settings.baseURL)
	settings.agentID = strings.TrimSpace(settings.agentID)
	if settings.groupID == "" && settings.baseURL == "" && settings.agentID == "" &&
		strings.TrimSpace(settings.redis.address) == "" {
		return AIConfig{}, nil
	}

	if settings.groupID == "" || settings.baseURL == "" || settings.agentID == "" {
		return AIConfig{}, errors.New("启用群问答时须同时配置测试群号、Letta 地址和 Agent ID")
	}
	groupID, ok := parsePositiveID(settings.groupID)
	if !ok {
		return AIConfig{}, errors.New("群问答的测试群号必须是正整数")
	}
	if _, allowed := allowedGroups[groupID]; !allowed {
		return AIConfig{}, errors.New("群问答的测试群号必须在群白名单内")
	}

	base, err := url.Parse(settings.baseURL)
	if err != nil || base.Hostname() == "" || (base.Scheme != "http" && base.Scheme != "https") {
		return AIConfig{}, errors.New("群问答的 Letta 地址必须是有效的 HTTP 或 HTTPS 地址")
	}
	if base.User != nil || base.RawQuery != "" || base.ForceQuery || base.Fragment != "" {
		return AIConfig{}, errors.New("群问答的 Letta 地址不能包含用户信息、查询参数或片段")
	}
	rawUUID, prefixed := strings.CutPrefix(settings.agentID, "agent-")
	agentUUID, err := uuid.Parse(rawUUID)
	if !prefixed || err != nil {
		return AIConfig{}, errors.New("群问答的 Letta Agent ID 必须为 agent-<UUID> 格式")
	}

	redis, err := parseChatRedis(settings.redis)
	if err != nil {
		return AIConfig{}, err
	}
	return AIConfig{
		GroupID:    groupID,
		MessageURL: base.JoinPath("v1", "agents", "agent-"+agentUUID.String(), "messages").String(),
		Redis:      redis,
	}, nil
}
