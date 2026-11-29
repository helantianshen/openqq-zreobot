// 校验群聊和 Letta Agent 的绑定关系
package config

import (
	json "encoding/json/v2"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"uuid"
)

// AIConfig 保存各群的 Letta 消息接口和共享的 Redis 配置
type AIConfig struct {
	MessageURLs map[int64]string
	Redis       ChatRedisConfig
}

type aiSettings struct {
	groupID     string
	baseURL     string
	agentID     string
	groupAgents string
	redis       redisSettings
}

func parseAIConfig(settings aiSettings, allowedGroups map[int64]struct{}) (AIConfig, error) {
	agents, err := parseAIGroupAgents(settings, allowedGroups)
	if err != nil {
		return AIConfig{}, err
	}
	baseURL := strings.TrimSpace(settings.baseURL)
	if len(agents) == 0 {
		if baseURL == "" && strings.TrimSpace(settings.redis.address) == "" {
			return AIConfig{}, nil
		}
		return AIConfig{}, errors.New("启用群问答须至少配置一个群和对应的 Agent")
	}

	base, err := url.Parse(baseURL)
	if err != nil || base.Hostname() == "" || (base.Scheme != "http" && base.Scheme != "https") {
		return AIConfig{}, errors.New("群问答的 Letta 地址必须是有效的 HTTP 或 HTTPS 地址")
	}
	if base.User != nil || base.RawQuery != "" || base.ForceQuery || base.Fragment != "" {
		return AIConfig{}, errors.New("群问答的 Letta 地址不能包含用户信息、查询参数或片段")
	}
	redis, err := parseChatRedis(settings.redis)
	if err != nil {
		return AIConfig{}, err
	}
	messageURLs := make(map[int64]string, len(agents))
	for groupID, agentID := range agents {
		messageURLs[groupID] = base.JoinPath("v1", "agents", agentID, "messages").String()
	}
	return AIConfig{
		MessageURLs: messageURLs,
		Redis:       redis,
	}, nil
}

// parseAIGroupAgents 合并原单群配置和群映射，校验群白名单和 Agent 隔离
func parseAIGroupAgents(settings aiSettings, allowedGroups map[int64]struct{}) (map[int64]string, error) {
	var bindings map[string]string
	if raw := strings.TrimSpace(settings.groupAgents); raw != "" {
		if err := json.Unmarshal([]byte(raw), &bindings); err != nil {
			return nil, errors.New("群问答映射必须是群号到 Letta Agent ID 的对象")
		}
	}

	group := strings.TrimSpace(settings.groupID)
	agent := strings.TrimSpace(settings.agentID)
	if group != "" || agent != "" {
		if group == "" || agent == "" {
			return nil, errors.New("单群问答的群号和 Letta Agent ID 必须同时填写")
		}
		if bound, exists := bindings[group]; exists && strings.TrimSpace(bound) != agent {
			return nil, errors.New("单群设置与群映射中的 Letta Agent 不一致")
		}
		if bindings == nil {
			bindings = make(map[string]string, 1)
		}
		bindings[group] = agent
	}

	agents := make(map[int64]string, len(bindings))
	usedAgents := make(map[string]int64, len(bindings))
	for rawGroup, rawAgent := range bindings {
		groupID, ok := parsePositiveID(rawGroup)
		if !ok {
			return nil, errors.New("群问答的群号必须是正整数")
		}
		if _, allowed := allowedGroups[groupID]; !allowed {
			return nil, fmt.Errorf("AI 群 %d 必须在群白名单内", groupID)
		}
		if _, exists := agents[groupID]; exists {
			return nil, fmt.Errorf("AI 群 %d 重复配置", groupID)
		}
		rawUUID, prefixed := strings.CutPrefix(strings.TrimSpace(rawAgent), "agent-")
		agentUUID, err := uuid.Parse(rawUUID)
		if !prefixed || err != nil {
			return nil, fmt.Errorf("AI 群 %d 的 Letta Agent ID 必须为 agent-<UUID> 格式", groupID)
		}
		agentID := "agent-" + agentUUID.String()
		if other, exists := usedAgents[agentID]; exists {
			return nil, fmt.Errorf("AI 群 %d 与 %d 需要各自的 Letta Agent", groupID, other)
		}
		usedAgents[agentID] = groupID
		agents[groupID] = agentID
	}
	return agents, nil
}
