package dao

import (
	"github.com/mi991203/SchoolManagement/backend/model"

	"gorm.io/gorm"
)

type schoolDAO struct{ *baseDAO }

// NewSchoolDAO binds native GORM operations to the entity and caller's session.
func NewSchoolDAO(tx *gorm.DB) *schoolDAO {
	return &schoolDAO{baseDAO: NewBaseDAO(tx.Model(&model.School{}).Session(&gorm.Session{}))}
}
func SchoolName(name string) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if name == "" {
			return db
		}
		return db.Where("LOCATE(?, name) > 0", name)
	}
}
