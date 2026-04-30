package repository

import (
	"bind-server-manager/internal/model"

	"gorm.io/gorm"
)

// RecordRepository DNS 记录持久化层
type RecordRepository struct {
	db *gorm.DB
}

// NewRecordRepository 创建记录仓库
func NewRecordRepository(db *gorm.DB) *RecordRepository {
	return &RecordRepository{db: db}
}

// Create 创建记录
func (r *RecordRepository) Create(record *model.Record) error {
	return r.db.Create(record).Error
}

// BatchCreate 批量创建记录
func (r *RecordRepository) BatchCreate(records []model.Record) error {
	return r.db.CreateInBatches(records, 100).Error
}

// GetByID 获取单条记录
func (r *RecordRepository) GetByID(id uint) (*model.Record, error) {
	var record model.Record
	if err := r.db.First(&record, id).Error; err != nil {
		return nil, err
	}
	return &record, nil
}

// ListByZoneID 获取 Zone 下的所有记录
func (r *RecordRepository) ListByZoneID(zoneID uint, recordType string, disabled *bool) ([]model.Record, error) {
	var records []model.Record
	query := r.db.Where("zone_id = ?", zoneID)

	if recordType != "" {
		query = query.Where("type = ?", recordType)
	}
	if disabled != nil {
		query = query.Where("disabled = ?", *disabled)
	}

	if err := query.Order("sort_order ASC, type ASC, name ASC").Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}

// Update 更新记录
func (r *RecordRepository) Update(record *model.Record) error {
	return r.db.Save(record).Error
}

// Delete 删除记录
func (r *RecordRepository) Delete(id uint) error {
	return r.db.Delete(&model.Record{}, id).Error
}

// DeleteByZoneID 删除 Zone 下所有记录
func (r *RecordRepository) DeleteByZoneID(zoneID uint) error {
	return r.db.Where("zone_id = ?", zoneID).Delete(&model.Record{}).Error
}
