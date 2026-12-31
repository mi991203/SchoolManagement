package dao

import (
	"context"
	"database/sql"
	"errors"
	"time"

	driver "github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// DB is the native GORM session used to propagate a transaction to entity DAOs.
type DB = gorm.DB

// baseDAO promotes GORM's CRUD and chain methods without reimplementing them.
type baseDAO struct{ *gorm.DB }

func NewBaseDAO(tx *gorm.DB) *baseDAO { return &baseDAO{DB: tx} }
func ByID(id uint64) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB { return db.Where("id = ?", id) }
}
func ForUpdate(db *gorm.DB) *gorm.DB { return db.Clauses(clause.Locking{Strength: "UPDATE"}) }
func Page(page, size int32) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Order("created_at DESC, id DESC").Offset(int((int64(page) - 1) * int64(size))).Limit(int(size))
	}
}

// Snapshot keeps list totals and rows in the same repeatable-read snapshot.
func Snapshot(ctx context.Context, db *DB, fn func(*DB) error) error {
	return db.WithContext(ctx).Transaction(fn, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
}
func Transaction(ctx context.Context, db *DB, fn func(*DB) error) error {
	var e error
	for attempt := 0; attempt < 3; attempt++ {
		e = db.WithContext(ctx).Transaction(fn)
		var m *driver.MySQLError
		if !errors.As(e, &m) || (m.Number != 1213 && m.Number != 1205) {
			return e
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(5+time.Now().UnixNano()%15) * time.Millisecond):
		}
	}
	return e
}

// IsNotFound keeps ORM error types inside the persistence package.
func IsNotFound(err error) bool { return errors.Is(err, gorm.ErrRecordNotFound) }
func MySQLNumber(err error) uint16 {
	var m *driver.MySQLError
	if errors.As(err, &m) {
		return m.Number
	}
	return 0
}
