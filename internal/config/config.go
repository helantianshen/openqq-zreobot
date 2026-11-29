// Package config 加载并校验机器人启动所需的配置
package config

import (
	json "encoding/json/v2"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

// Config 保存 OneBot 连接、访问限制、Minecraft RCON 和群问答配置
type Config struct {
	OneBotURL         string
	OneBotToken       string
	AllowedGroupIDs   map[int64]struct{}
	AllowedPrivateIDs map[int64]struct{}
	RCON              RCONConfig
	AI                AIConfig
}

// Load 在生产环境读取进程环境变量，在开发环境读取仓库根目录下的 config/config.yaml
func Load() (Config, error) {
	var cfg Config
	var rconJSON []byte
	var ai aiSettings
	readIDs := readEnvIDs
	if os.Getenv("BOT_ENV") == "production" {
		cfg.OneBotURL = os.Getenv("ONEBOT_WS_URL")
		cfg.OneBotToken = os.Getenv("ONEBOT_TOKEN")
		rconJSON = []byte(strings.TrimSpace(os.Getenv("RCON_CONFIG")))
		ai = aiSettings{
			groupID:     os.Getenv("AI_GROUP_ID"),
			baseURL:     os.Getenv("LETTA_BASE_URL"),
			agentID:     os.Getenv("LETTA_AGENT_ID"),
			groupAgents: os.Getenv("AI_GROUP_AGENTS"),
			redis: redisSettings{
				address:      os.Getenv("AI_REDIS_ADDRESS"),
				bufferLimit:  os.Getenv("AI_REDIS_BUFFER_LIMIT"),
				retention:    os.Getenv("AI_REDIS_RETENTION"),
				contextLimit: os.Getenv("AI_REDIS_CONTEXT_LIMIT"),
			},
		}
	} else {
		reader := viper.New()
		reader.SetConfigFile("config/config.yaml")
		if err := reader.ReadInConfig(); err != nil {
			return Config{}, fmt.Errorf("读取开发配置失败：%w", err)
		}
		cfg.OneBotURL = reader.GetString("onebot.ws_url")
		cfg.OneBotToken = reader.GetString("onebot.token")
		groupAgents, err := json.Marshal(reader.Get("ai.groups"))
		if err != nil {
			return Config{}, errors.New("ai.groups 无法解析为群号到 Agent ID 的映射")
		}
		ai = aiSettings{
			groupID:     reader.GetString("ai.group_id"),
			baseURL:     reader.GetString("ai.letta_base_url"),
			agentID:     reader.GetString("ai.letta_agent_id"),
			groupAgents: string(groupAgents),
			redis: redisSettings{
				address:      reader.GetString("ai.redis.address"),
				bufferLimit:  reader.GetString("ai.redis.buffer_limit"),
				retention:    reader.GetString("ai.redis.retention"),
				contextLimit: reader.GetString("ai.redis.context_limit"),
			},
		}
		rconJSON, err = encodeRCONSection(reader.Get("rcon"))
		if err != nil {
			return Config{}, err
		}
		readIDs = func(key string) (map[int64]struct{}, error) {
			return readYAMLIDs(reader, key)
		}
	}

	endpoint, err := url.Parse(cfg.OneBotURL)
	if err != nil || endpoint.Hostname() == "" || (endpoint.Scheme != "ws" && endpoint.Scheme != "wss") {
		return Config{}, errors.New("请配置有效的 OneBot WebSocket 地址")
	}
	if cfg.OneBotToken == "" {
		return Config{}, errors.New("请配置 OneBot Access Token")
	}
	cfg.AllowedGroupIDs, err = readIDs("allowed_group_ids")
	if err != nil {
		return Config{}, err
	}
	cfg.AllowedPrivateIDs, err = readIDs("allowed_private_ids")
	if err != nil {
		return Config{}, err
	}
	cfg.RCON, err = parseRCONConfig(rconJSON, cfg.AllowedPrivateIDs)
	if err != nil {
		return Config{}, err
	}
	cfg.AI, err = parseAIConfig(ai, cfg.AllowedGroupIDs)
	if err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func readEnvIDs(key string) (map[int64]struct{}, error) {
	name := strings.ToUpper(key)
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return nil, nil
	}
	return parseIDs(name, strings.Split(raw, ","))
}

func readYAMLIDs(reader *viper.Viper, key string) (map[int64]struct{}, error) {
	name := "access." + key
	raw := reader.Get(name)
	if raw == nil {
		return nil, nil
	}
	entries, ok := raw.([]any)
	if !ok {
		return nil, fmt.Errorf("%s 必须是号码列表", name)
	}

	values := make([]string, 0, len(entries))
	for i, entry := range entries {
		switch entry := entry.(type) {
		case string:
			values = append(values, entry)
		case int, int64, uint64:
			values = append(values, fmt.Sprint(entry))
		default:
			return nil, fmt.Errorf("%s 第 %d 项必须是正整数", name, i+1)
		}
	}
	return parseIDs(name, values)
}

func parseIDs(name string, values []string) (map[int64]struct{}, error) {
	ids := make(map[int64]struct{}, len(values))
	for i, value := range values {
		id, ok := parsePositiveID(value)
		if !ok {
			return nil, fmt.Errorf("%s 第 %d 项必须是有效的正整数", name, i+1)
		}
		ids[id] = struct{}{}
	}
	return ids, nil
}

func parsePositiveID(value string) (int64, bool) {
	id, err := strconv.ParseUint(strings.TrimSpace(value), 10, 63)
	return int64(id), err == nil && id > 0
}
