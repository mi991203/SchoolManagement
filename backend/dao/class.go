package dao

import (
	"github.com/mi991203/SchoolManagement/backend/model"

	"gorm.io/gorm"
)

type classDAO struct{ *baseDAO }

// NewClassDAO binds native GORM operations to the entity and caller's session.
func NewClassDAO(tx *gorm.DB) *classDAO {
	return &classDAO{baseDAO: NewBaseDAO(tx.Model(&model.Class{}).Session(&gorm.Session{}))}
}
func ClassSchool(id uint64) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB { return db.Where(&model.Class{SchoolID: id}) }
}
func ClassGrade(grade string) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB { return db.Where(&model.Class{Grade: grade}) }
}
