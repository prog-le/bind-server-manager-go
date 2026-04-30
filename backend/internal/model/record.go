package model

import "time"

// RecordType DNS 记录类型
type RecordType string

const (
	RecordTypeA     RecordType = "A"
	RecordTypeAAAA  RecordType = "AAAA"
	RecordTypeCNAME RecordType = "CNAME"
	RecordTypeMX    RecordType = "MX"
	RecordTypeTXT   RecordType = "TXT"
	RecordTypeNS    RecordType = "NS"
	RecordTypeSRV   RecordType = "SRV"
	RecordTypeSOA   RecordType = "SOA"
	RecordTypePTR   RecordType = "PTR"
	RecordTypeCAA   RecordType = "CAA"
)

// Record DNS 记录模型
type Record struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	ZoneID    uint       `gorm:"index;not null" json:"zone_id"`
	ViewID    *uint      `gorm:"index" json:"view_id,omitempty"` // 可关联视图

	Name     string     `gorm:"size:255;not null" json:"name"`   // @, www, mail, ...
	Type     RecordType `gorm:"size:20;not null;index" json:"type"`
	Value    string     `gorm:"type:text;not null" json:"value"` // IP / 域名 / 文本
	TTL      int        `gorm:"default:0" json:"ttl"`            // 0 = 继承 Zone 默认
	Priority int        `gorm:"default:0" json:"priority"`       // MX/SRV 优先级

	// 状态
	Disabled  bool       `gorm:"default:false" json:"disabled"`
	Comment   string     `gorm:"size:512" json:"comment"` // 运维备注

	// 排序
	SortOrder int `gorm:"default:0" json:"sort_order"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// 关联
	Zone *Zone `gorm:"foreignKey:ZoneID" json:"zone,omitempty"`
}
