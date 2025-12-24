package controller

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/linxiaobaoi/goRelesc/config"
	"github.com/linxiaobaoi/goRelesc/service"
	"net/http"
)

// 发送验证码
func SendCms(c *gin.Context) {
	email := c.PostForm("email")
	str, err := service.Send(email)
	if err == false {
		data := config.ReturnErrorMessage(0, str)
		c.JSON(http.StatusOK, data)
		return
	} else {
		// 记录操作日志到 Redis 队列
		logService := &service.LogService{}
		logErr := logService.RecordOperationLog(
			0, // 用户ID，如果有的话
			"send_cms",
			"发送验证码到邮箱: "+email,
			c.ClientIP(),
		)
		if logErr != nil {
			// 记录日志失败，但不影响主要业务
			fmt.Printf("记录操作日志失败: %v\n", logErr)
		}

		data := config.ReturnMessage(1, "发送成功", str)
		c.JSON(http.StatusOK, data)
		return
	}
}

func TestOptionLog(c *gin.Context) {
	fmt.Sprint("数据打印")
	logService := &service.LogService{}
	
	// 异步记录日志，执行500次
	for i := 0; i < 500; i++ {
		go func(index int) {
			logErr := logService.RecordOperationLog(
				0, // 用户ID，如果有的话
				"send_cms",
				fmt.Sprintf("发送验证码到邮箱: 1111 - 次数: %d", index),
				c.ClientIP(),
			)
			if logErr != nil {
				fmt.Printf("异步记录操作日志失败: %v\n", logErr)
			}
		}(i)
	}
	
	data := config.ReturnMessage(1, "成功", "")
	c.JSON(http.StatusOK, data)
	return
}
