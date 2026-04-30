package repository

import (
	"bind-server-manager/internal/model"

	"gorm.io/gorm"
)

// ZoneRepository Zone 持久化层
type ZoneRepository struct {
	db *gorm.DB
}

// NewZoneRepository 创建 Zone 仓库
func NewZoneRepository(db *gorm.DB) *ZoneRepository {
	return &ZoneRepository{db: db}
}

// Create 创建 Zone
func (r *ZoneRepository) Create(zone *model.Zone) error {
	return r.db.Create(zone).Error
}

// GetByID 根据 ID 获取 Zone
func (r *ZoneRepository) GetByID(id uint) (*model.Zone, error) {
	var zone model.Zone
	if err := r.db.Preload("Records").First(&zone, id).Error; err != nil {
		return nil, err
	}
	return &zone, nil
}

// GetByName 根据域名获取 Zone
func (r *ZoneRepository) GetByName(name string) (*model.Zone, error) {
	var zone model.Zone
	if err := r.db.Where("name = ?", name).Preload("Records").First(&zone).Error; err != nil {
		return nil, err
	}
	return &zone, nil
}

// List 获取 Zone 列表
func (r *ZoneRepository) List(page, pageSize int, status string) ([]model.Zone, int64, error) {
	var zones []model.Zone
	var total int64

	query := r.db.Model(&model.Zone{})
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("name ASC").Find(&zones).Error; err != nil {
		return nil, 0, err
	}

	return zones, total, nil
}

// Update 更新 Zone
func (r *ZoneRepository) Update(zone *model.Zone) error {
	return r.db.Save(zone).Error
}

// Delete 删除 Zone
func (r *ZoneRepository) Delete(id uint) error {
	return r.db.Delete(&model.Zone{}, id).Error
}

// IncrementSerial 自增 Serial 号
func (r *ZoneRepository) IncrementSerial(id uint) error {
	return r.db.Model(&model.Zone{}).Where("id = ?", id).
		UpdateColumn("serial_number", gorm.Expr("serial_number + 1")).Error
}
