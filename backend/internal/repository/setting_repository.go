package repository

import (
	"bind-server-manager/internal/model"

	"gorm.io/gorm"
)

type SettingRepository struct {
	db *gorm.DB
}

func NewSettingRepository(db *gorm.DB) *SettingRepository {
	return &SettingRepository{db: db}
}

func (r *SettingRepository) GetAll() ([]model.SystemSetting, error) {
	var list []model.SystemSetting
	err := r.db.Order("id asc").Find(&list).Error
	return list, err
}

func (r *SettingRepository) GetByKey(key string) (*model.SystemSetting, error) {
	var s model.SystemSetting
	err := r.db.Where("key = ?", key).First(&s).Error
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SettingRepository) Upsert(key, value string) error {
	return r.db.
		Where("key = ?", key).
		Assign(model.SystemSetting{Value: value}).
		FirstOrCreate(&model.SystemSetting{Key: key, Value: value}).
		Error
}
