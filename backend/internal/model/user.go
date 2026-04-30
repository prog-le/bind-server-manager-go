package model

import "time"

// 预定义角色
const (
	RoleSuperAdmin string = "super_admin"
	RoleOpsAdmin   string = "ops_admin"
	RoleAuditAdmin string = "audit_admin"
)

// AllRoles 所有可用角色
var AllRoles = []string{RoleSuperAdmin, RoleOpsAdmin, RoleAuditAdmin}

// IsRoleAllowed 判断角色是否合法
func IsRoleAllowed(role string) bool {
	for _, r := range AllRoles {
		if r == role {
			return true
		}
	}
	return false
}

// RoleCanWrite 返回该角色是否有写入权限
func RoleCanWrite(role string) bool {
	return role == RoleSuperAdmin || role == RoleOpsAdmin
}

// User 管理员用户模型
type User struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	Username     string     `gorm:"uniqueIndex;size:100;not null" json:"username"`
	PasswordHash string     `gorm:"size:255;not null" json:"-"`
	Email        string     `gorm:"size:255" json:"email"`
	Role         string     `gorm:"size:20;default:ops_admin" json:"role"`
	IsActive     bool       `gorm:"default:true" json:"is_active"`
	LastLoginAt  *time.Time `json:"last_login_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
