// Package config 加载并校验机器人启动所需的配置
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"

	"github.com/spf13/viper"
)

// Config 保存连接 OneBot 服务所需的地址和访问令牌
type Config struct {
	OneBotURL   string
	OneBotToken string
}

// Load 在生产环境读取镜像环境变量，在开发环境读取仓库根目录下的 config/config.yaml
func Load() (Config, error) {
	var cfg Config
	if os.Getenv("BOT_ENV") == "production" {
		cfg.OneBotURL = os.Getenv("ONEBOT_WS_URL")
		cfg.OneBotToken = os.Getenv("ONEBOT_TOKEN")
	} else {
		reader := viper.New()
		reader.SetConfigFile("config/config.yaml")
		if err := reader.ReadInConfig(); err != nil {
			return Config{}, fmt.Errorf("读取开发配置失败：%w", err)
		}
		cfg.OneBotURL = reader.GetString("onebot.ws_url")
		cfg.OneBotToken = reader.GetString("onebot.token")
	}
	endpoint, err := url.Parse(cfg.OneBotURL)
	if err != nil || endpoint.Hostname() == "" || (endpoint.Scheme != "ws" && endpoint.Scheme != "wss") {
		return Config{}, errors.New("请配置有效的 OneBot WebSocket 地址")
	}
	if cfg.OneBotToken == "" {
		return Config{}, errors.New("请配置 OneBot Access Token")
	}
	return cfg, nil
}
