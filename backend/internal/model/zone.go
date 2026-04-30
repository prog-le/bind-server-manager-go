package model

import "time"

type ZoneStatus string

const (
	ZoneStatusActive   ZoneStatus = "active"
	ZoneStatusInactive ZoneStatus = "inactive"
	ZoneStatusError    ZoneStatus = "error"
)

// ZoneForwardPolicy 转发策略
type ZoneForwardPolicy string

const (
	ForwardPolicyOnly  ZoneForwardPolicy = "only"
	ForwardPolicyFirst ZoneForwardPolicy = "first"
)

// Zone 域名（区域）模型
type Zone struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	Name         string     `gorm:"uniqueIndex;size:255;not null" json:"name"`       // example.com
	DisplayName  string     `gorm:"size:255" json:"display_name"`                    // 显示名称
	ZoneType     string     `gorm:"size:20;default:master;not null" json:"zone_type"` // master / slave / forward / hint
	Status       ZoneStatus `gorm:"size:20;default:active" json:"status"`
	SerialNumber uint64     `gorm:"default:2026043001" json:"serial_number"`

	// SOA 配置（JSON）
	PrimaryNS   string `gorm:"size:255" json:"primary_ns"`
	AdminEmail  string `gorm:"size:255" json:"admin_email"`
	Refresh     int    `gorm:"default:7200" json:"refresh"`
	Retry       int    `gorm:"default:3600" json:"retry"`
	Expire      int    `gorm:"default:1209600" json:"expire"`
	DefaultTTL  int    `gorm:"default:3600" json:"default_ttl"`

	// Zone 文件路径
	ZoneFilePath string `gorm:"size:512" json:"zone_file_path"`

	// 转发 Zone 配置
	Forwarders    string `gorm:"size:1024" json:"forwarders"`              // 逗号分隔的目标 IP，如 "8.8.8.8,1.1.1.1"
	ForwardPolicy string `gorm:"size:10;default:only" json:"forward_policy"` // only / first

	// 关联
	Records []Record `gorm:"foreignKey:ZoneID" json:"records,omitempty"`
	Views   []View   `gorm:"many2many:zone_views;" json:"views,omitempty"`

	CreatedBy uint      `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// View DNS 视图（用于内外网分离）
type View struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"uniqueIndex;size:100;not null" json:"name"`
	Description string    `gorm:"size:255" json:"description"`
	MatchClients string   `gorm:"size:512" json:"match_clients"` // acl 匹配规则
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
