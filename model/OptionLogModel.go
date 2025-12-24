package model

import "time"

type OptionLog struct {
	ID        int       `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID    int       `json:"user_id" gorm:"column:user_id"`
	Operation string    `json:"operation" gorm:"column:operation"`
	Content   string    `json:"content" gorm:"column:content;type:text"`
	IPAddress string    `json:"ip_address" gorm:"column:ip_address"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at;type:timestamp;default:CURRENT_TIMESTAMP"`
}

// TableName 指定表名
func (OptionLog) TableName() string {
	return "option_log"
}