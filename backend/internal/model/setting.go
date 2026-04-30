package model

import "time"

// SystemSetting 系统设置（键值对存储）
type SystemSetting struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Key       string    `gorm:"uniqueIndex;size:100;not null" json:"key"`
	Value     string    `gorm:"type:text;not null" json:"value"`
	Label     string    `gorm:"size:255" json:"label"`          // 设置项中文名
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// 预定义设置键
const (
	SettingDefaultTTL           = "default_ttl"
	SettingJWTExpiration        = "jwt_expiration"
	SettingAuditLogRetentionDays = "audit_log_retention_days"
)
