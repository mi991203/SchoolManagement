package logic

import (
	"time"

	"github.com/mi991203/SchoolManagement/backend/dao"
)

// Open initializes persistence and checks the explicitly applied migration.
func Open(dsn string) (*Server, func(), error) {
	db, e := dao.Open(dsn)
	if e != nil {
		return nil, nil, e
	}
	raw, e := db.DB()
	if e != nil {
		return nil, nil, e
	}
	closeDB := func() { _ = raw.Close() }
	raw.SetMaxOpenConns(20)
	raw.SetMaxIdleConns(5)
	raw.SetConnMaxLifetime(5 * time.Minute)
	if e = dao.Check(db); e != nil {
		closeDB()
		return nil, nil, e
	}
	return &Server{DB: db}, closeDB, nil
}
