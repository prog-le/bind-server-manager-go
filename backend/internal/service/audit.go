package service

import (
	"time"

	"bind-server-manager/internal/model"

	"gorm.io/gorm"
)

// AuditService 审计日志服务
type AuditService struct {
	db *gorm.DB
}

func NewAuditService(db *gorm.DB) *AuditService {
	return &AuditService{db: db}
}

// Log 记录操作日志
func (s *AuditService) Log(operatorID uint, operator, action, targetType, targetID, targetName string, opts ...AuditOption) {
	entry := model.AuditLog{
		OperatorID: operatorID,
		Operator:   operator,
		Action:     action,
		TargetType: targetType,
		TargetID:   targetID,
		TargetName: targetName,
		Status:     "success",
		CreatedAt:  time.Now(),
	}
	for _, opt := range opts {
		opt(&entry)
	}
	if err := s.db.Create(&entry).Error; err != nil {
		// 审计日志写入失败不应影响主流程
	}
}

// AuditOption 审计日志可选参数
type AuditOption func(*model.AuditLog)

func WithOldValue(v string) AuditOption {
	return func(l *model.AuditLog) { l.OldValue = v }
}

func WithNewValue(v string) AuditOption {
	return func(l *model.AuditLog) { l.NewValue = v }
}

func WithDiff(d string) AuditOption {
	return func(l *model.AuditLog) { l.Diff = d }
}

func WithStatus(s string) AuditOption {
	return func(l *model.AuditLog) { l.Status = s }
}

func WithRemark(r string) AuditOption {
	return func(l *model.AuditLog) { l.Remark = r }
}

func WithClientIP(ip string) AuditOption {
	return func(l *model.AuditLog) { l.ClientIP = ip }
}
