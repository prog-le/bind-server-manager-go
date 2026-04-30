package model

import "time"

// ServerRole DNS 服务器角色
type ServerRole string

const (
	ServerRoleMaster ServerRole = "master"
	ServerRoleSlave  ServerRole = "slave"
)

// ServerStatus 服务器状态
type ServerStatus string

const (
	ServerStatusOnline  ServerStatus = "online"
	ServerStatusOffline ServerStatus = "offline"
	ServerStatusError   ServerStatus = "error"
)

// DNSServer DNS 服务器模型
type DNSServer struct {
	ID          uint         `gorm:"primaryKey" json:"id"`
	Hostname    string       `gorm:"size:255;not null" json:"hostname"`
	IPAddress   string       `gorm:"size:45;not null" json:"ip_address"`
	SSHPort     int          `gorm:"default:22" json:"ssh_port"`
	Role        ServerRole   `gorm:"size:20;not null;default:master" json:"role"`
	Status      ServerStatus `gorm:"size:20;default:offline" json:"status"`
	BindVersion string       `gorm:"size:100" json:"bind_version"`

	// 认证信息（加密存储）
	SSHUser     string `gorm:"size:100;not null" json:"-"`
	SSHPassword string `gorm:"size:512;not null" json:"-"` // 加密存储
	SSHKeyPath  string `gorm:"size:512" json:"-"`          // 可选密钥路径

	// BIND 路径
	RndcPath      string `gorm:"size:512" json:"rndc_path"`
	ZoneDir       string `gorm:"size:512" json:"zone_dir"`
	NamedConfPath string `gorm:"size:512" json:"named_conf_path"`

	// 监控
	LastSeenAt *time.Time `json:"last_seen_at"`
	LastError  string     `gorm:"size:1024" json:"last_error,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AuditLog 操作审计日志
type AuditLog struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	OperatorID uint      `json:"operator_id"`
	Operator   string    `gorm:"size:100" json:"operator"`  // 用户名
	Action     string    `gorm:"size:50;not null;index" json:"action"` // create / update / delete / reload / sync
	TargetType string    `gorm:"size:50;not null" json:"target_type"`  // zone / record / server / config
	TargetID   string    `gorm:"size:100" json:"target_id"`
	TargetName string    `gorm:"size:255" json:"target_name"`

	OldValue   string    `gorm:"type:text" json:"old_value"`   // JSON
	NewValue   string    `gorm:"type:text" json:"new_value"`   // JSON
	Diff       string    `gorm:"type:text" json:"diff"`        // 变更差异描述
	Status     string    `gorm:"size:20;default:success" json:"status"` // success / pending / rejected
	Remark     string    `gorm:"size:1024" json:"remark"`       // 备注/原因

	ClientIP   string    `gorm:"size:45" json:"client_ip"`
	CreatedAt  time.Time `json:"created_at"`
}
