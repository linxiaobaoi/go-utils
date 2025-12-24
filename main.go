package main

import (
	"github.com/linxiaobaoi/goRelesc/config"
	"github.com/linxiaobaoi/goRelesc/router"
	"github.com/linxiaobaoi/goRelesc/service"
)

func main() {
	config.InitMySQL()
	config.InitRedis()

	// 启动日志处理器
	logService := &service.LogService{}
	logService.StartLogProcessor()

	router.AppRouter()
}
