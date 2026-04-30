package service

import (
	"bind-server-manager/internal/model"
	"bind-server-manager/internal/repository"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type SettingsService struct {
	settingRepo *repository.SettingRepository
	userRepo    *repository.UserRepository
	db          *gorm.DB
}

func NewSettingsService(
	settingRepo *repository.SettingRepository,
	userRepo *repository.UserRepository,
	db *gorm.DB,
) *SettingsService {
	return &SettingsService{
		settingRepo: settingRepo,
		userRepo:    userRepo,
		db:          db,
	}
}

// ── 系统设置 ──

func (s *SettingsService) GetAllSettings() ([]model.SystemSetting, error) {
	return s.settingRepo.GetAll()
}

func (s *SettingsService) UpdateSetting(key, value string) error {
	return s.settingRepo.Upsert(key, value)
}

// ── 服务器配置 ──

func (s *SettingsService) UpdateMasterServer(host string, port int, user, password, zoneDir, namedConfPath string) error {
	// 更新 master 端服务器配置记录
	var server model.DNSServer
	err := s.db.Where("role = ?", model.ServerRoleMaster).First(&server).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			server = model.DNSServer{
				Hostname:      host,
				SSHPort:       port,
				Role:          model.ServerRoleMaster,
				SSHUser:       user,
				SSHPassword:   password,
				ZoneDir:       zoneDir,
				NamedConfPath: namedConfPath,
			}
			return s.db.Create(&server).Error
		}
		return err
	}
	return s.db.Model(&server).Updates(map[string]interface{}{
		"hostname":       host,
		"ssh_port":       port,
		"ssh_user":       user,
		"ssh_password":   password,
		"zone_dir":       zoneDir,
		"named_conf_path": namedConfPath,
	}).Error
}

func (s *SettingsService) UpdateSlaveServer(host string, port int, user, password, zoneDir, namedConfPath string) error {
	var server model.DNSServer
	err := s.db.Where("role = ?", model.ServerRoleSlave).First(&server).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			server = model.DNSServer{
				Hostname:      host,
				SSHPort:       port,
				Role:          model.ServerRoleSlave,
				SSHUser:       user,
				SSHPassword:   password,
				ZoneDir:       zoneDir,
				NamedConfPath: namedConfPath,
			}
			return s.db.Create(&server).Error
		}
		return err
	}
	return s.db.Model(&server).Updates(map[string]interface{}{
		"hostname":       host,
		"ssh_port":       port,
		"ssh_user":       user,
		"ssh_password":   password,
		"zone_dir":       zoneDir,
		"named_conf_path": namedConfPath,
	}).Error
}

// ── 用户管理 ──

func (s *SettingsService) ListUsers() ([]model.User, error) {
	return s.userRepo.List()
}

func (s *SettingsService) CreateUser(username, password, email, role string) (*model.User, error) {
	if !model.IsRoleAllowed(role) {
		return nil, &ValidationError{Field: "role", Message: "无效的角色"}
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user := &model.User{
		Username:     username,
		PasswordHash: string(hash),
		Email:        email,
		Role:         role,
		IsActive:     true,
	}
	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *SettingsService) UpdateUser(id uint, email, role string, isActive *bool) (*model.User, error) {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if email != "" {
		user.Email = email
	}
	if role != "" {
		if !model.IsRoleAllowed(role) {
			return nil, &ValidationError{Field: "role", Message: "无效的角色"}
		}
		user.Role = role
	}
	if isActive != nil {
		user.IsActive = *isActive
	}
	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *SettingsService) DeleteUser(id uint) error {
	return s.userRepo.Delete(id)
}

func (s *SettingsService) ChangePassword(userID uint, oldPassword, newPassword string) error {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPassword)); err != nil {
		return &ValidationError{Field: "old_password", Message: "当前密码错误"}
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.db.Model(user).Update("password_hash", string(hash)).Error
}

// ── 审计日志 ──

func (s *SettingsService) ListAuditLogs(page, pageSize int) ([]model.AuditLog, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	var logs []model.AuditLog
	var total int64
	s.db.Model(&model.AuditLog{}).Count(&total)
	err := s.db.Order("created_at desc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&logs).Error
	return logs, total, err
}
