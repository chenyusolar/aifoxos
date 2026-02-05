package db

import (
	"encoding/json"
	"time"

	"github.com/aifoxos/aifox/internal/shared/types"
	"gorm.io/gorm/clause"
)

// SetSystemSetting saves a system setting
func (db *DB) SetSystemSetting(key string, value interface{}) error {
	valBytes, err := json.Marshal(value)
	if err != nil {
		return err
	}

	setting := types.SystemSetting{
		Key:       key,
		Value:     string(valBytes),
		UpdatedAt: time.Now(),
	}

	// Upsert: Create or Update based on Key
	return db.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at"}),
	}).Create(&setting).Error
}

// GetSystemSetting retrieves a system setting
func (db *DB) GetSystemSetting(key string, dest interface{}) error {
	var setting types.SystemSetting
	err := db.DB.Where("key = ?", key).First(&setting).Error
	if err != nil {
		return err
	}

	return json.Unmarshal([]byte(setting.Value), dest)
}
