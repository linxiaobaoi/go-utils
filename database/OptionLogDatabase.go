package database

import (
	"fmt"
	"github.com/linxiaobaoi/goRelesc/config"
	"github.com/linxiaobaoi/goRelesc/model"
	"gorm.io/gorm"
)

// CheckAndInitOptionLogTable 检查并初始化操作日志表
func CheckAndInitOptionLogTable(db *gorm.DB) error {
	fmt.Sprintf("检查操作日志表是否存在")
	// 检查表是否存在
	if !db.Migrator().HasTable(&model.OptionLog{}) {
		// 创建表
		err := db.Migrator().CreateTable(&model.OptionLog{})
		if err != nil {
			return err
		}
		fmt.Sprintf("操作日志表创建成功")
	} else {
		fmt.Sprintf("操作日志表已存在")
	}
	return nil
}

// GetDB 获取数据库连接
func GetDB() *gorm.DB {
	return config.DB
}
