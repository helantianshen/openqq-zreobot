// Package config 加载并校验机器人启动所需的配置
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

// Config 保存 OneBot 连接、访问限制和 Minecraft RCON 配置
type Config struct {
	OneBotURL         string
	OneBotToken       string
	AllowedGroupIDs   map[int64]struct{}
	AllowedPrivateIDs map[int64]struct{}
	RCON              RCONConfig
}

// Load 在生产环境读取进程环境变量，在开发环境读取仓库根目录下的 config/config.yaml
func Load() (Config, error) {
	var cfg Config
	var rconJSON []byte
	readIDs := readEnvIDs
	if os.Getenv("BOT_ENV") == "production" {
		cfg.OneBotURL = os.Getenv("ONEBOT_WS_URL")
		cfg.OneBotToken = os.Getenv("ONEBOT_TOKEN")
		rconJSON = []byte(strings.TrimSpace(os.Getenv("RCON_CONFIG")))
	} else {
		reader := viper.New()
		reader.SetConfigFile("config/config.yaml")
		if err := reader.ReadInConfig(); err != nil {
			return Config{}, fmt.Errorf("读取开发配置失败：%w", err)
		}
		cfg.OneBotURL = reader.GetString("onebot.ws_url")
		cfg.OneBotToken = reader.GetString("onebot.token")
		var err error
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
