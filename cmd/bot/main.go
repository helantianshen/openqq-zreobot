// 机器人进程入口加载配置并启动应用
package main

import (
	"log"

	"github.com/helantianshen/openqq-zerobot/internal/app"
	"github.com/helantianshen/openqq-zerobot/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	app.Run(cfg)
}
