package dao

import (
	"github.com/mi991203/SchoolManagement/backend/model"

	"gorm.io/gorm"
)

type studentDAO struct{ *baseDAO }

// NewStudentDAO binds native GORM operations to the entity and caller's session.
func NewStudentDAO(tx *gorm.DB) *studentDAO {
	return &studentDAO{baseDAO: NewBaseDAO(tx.Model(&model.Student{}).Session(&gorm.Session{}))}
}
func StudentSchool(id uint64) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB { return db.Where(&model.Student{SchoolID: id}) }
}
func StudentClass(id uint64) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB { return db.Where(&model.Student{ClassID: id}) }
}
func StudentNumber(no string) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB { return db.Where(&model.Student{StudentNo: no}) }
}
func StudentName(name string) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if name == "" {
			return db
		}
		return db.Where("LOCATE(?, name) > 0", name)
	}
}
