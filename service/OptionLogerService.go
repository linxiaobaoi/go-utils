package service

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/linxiaobaoi/goRelesc/config"
	"github.com/linxiaobaoi/goRelesc/database"
	"github.com/linxiaobaoi/goRelesc/model"
	"time"
)

type LogService struct{}

// LogEntry 表示日志条目
type LogEntry struct {
	UserID    int       `json:"user_id"`
	Operation string    `json:"operation"`
	Content   string    `json:"content"`
	IPAddress string    `json:"ip_address"`
	CreatedAt time.Time `json:"created_at"`
}

// RecordOperationLog 将操作日志推送到 Redis 队列
func (ls *LogService) RecordOperationLog(userID int, operation string, content string, ipAddress string) error {
	logEntry := LogEntry{
		UserID:    userID,
		Operation: operation,
		Content:   content,
		IPAddress: ipAddress,
		CreatedAt: time.Now(),
	}

	// 将日志条目序列化为 JSON
	jsonData, err := json.Marshal(logEntry)
	if err != nil {
		return err
	}

	// 推送到 Redis 队列
	err = config.Red.RPush(context.Background(), "option_log_queue", jsonData).Err()
	if err != nil {
		return err
	}

	return nil
}

// ProcessLogQueue 从 Redis 队列中消费日志并写入数据库
func (ls *LogService) ProcessLogQueue() {
	for {
		// 从队列中阻塞获取日志条目
		result, err := config.Red.BLPop(context.Background(), 0, "option_log_queue").Result()
		if err != nil {
			fmt.Printf("从队列获取日志失败: %v\n", err)
			continue
		}

		// 解析日志数据
		var logEntry LogEntry
		err = json.Unmarshal([]byte(result[1]), &logEntry)
		if err != nil {
			fmt.Printf("解析日志数据失败: %v\n", err)
			continue
		}

		// 将日志写入数据库
		logModel := model.OptionLog{
			UserID:    logEntry.UserID,
			Operation: logEntry.Operation,
			Content:   logEntry.Content,
			IPAddress: logEntry.IPAddress,
			CreatedAt: logEntry.CreatedAt,
		}

		// 检查并创建表
		err = ls.checkAndInitTable()
		if err != nil {
			fmt.Printf("检查/创建表失败: %v\n", err)
			continue
		}

		// 插入数据库
		resultErr := database.GetDB().Create(&logModel).Error
		if resultErr != nil {
			fmt.Printf("插入数据库失败: %v\n", resultErr)
		} else {
			fmt.Printf("日志已成功写入数据库: %+v\n", logEntry)
		}
	}
}

// checkAndInitTable 检查并初始化操作日志表
func (ls *LogService) checkAndInitTable() error {
	db := database.GetDB()
	if db == nil {
		return fmt.Errorf("数据库连接未初始化")
	}

	// 检查表是否存在
	if !db.Migrator().HasTable(&model.OptionLog{}) {
		// 创建表
		err := db.Migrator().CreateTable(&model.OptionLog{})
		if err != nil {
			return err
		}
		fmt.Println("操作日志表创建成功")
	}

	return nil
}

// BatchRecordOperationLogs 批量记录日志到队列
func (ls *LogService) BatchRecordOperationLogs(logs []LogEntry) error {
	pipe := config.Red.Pipeline()

	for _, logEntry := range logs {
		jsonData, err := json.Marshal(logEntry)
		if err != nil {
			return err
		}
		pipe.RPush(context.Background(), "option_log_queue", jsonData)
	}

	_, err := pipe.Exec(context.Background())
	return err
}

// GetOperationLogs 从数据库查询操作日志
func (ls *LogService) GetOperationLogs(userID int, limit int, offset int) ([]model.OptionLog, error) {
	var logs []model.OptionLog

	// 检查并初始化表
	err := ls.checkAndInitTable()
	if err != nil {
		return nil, err
	}

	result := database.GetDB().Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&logs)
	return logs, result.Error
}

// StartLogProcessor 启动日志处理器
func (ls *LogService) StartLogProcessor() {
	fmt.Println("启动操作日志处理器...")
	go ls.ProcessLogQueue()
}
