package router

import (
	"github.com/gin-gonic/gin"
	"github.com/linxiaobaoi/goRelesc/controller"
	"gopkg.in/yaml.v3"
	"io/ioutil"
)

type Config struct {
	Server struct {
		Port string `yaml:"port"`
	} `yaml:"server"`
}

func AppRouter() {
	// 读取配置文件
	var config Config
	data, err := ioutil.ReadFile("./config/app.yml")
	if err != nil {
		panic("无法读取配置文件 app.yml: " + err.Error())
	}

	err = yaml.Unmarshal(data, &config)
	if err != nil {
		panic("解析配置文件失败: " + err.Error())
	}

	r := gin.Default()
	//用户路由
	user := r.Group("/user")
	{
		//发送验证码
		user.POST("/send", controller.SendCms)
		user.GET("/test", controller.TestOptionLog)
	}

	// 使用配置文件中的端口号
	r.Run(":" + config.Server.Port)
}
