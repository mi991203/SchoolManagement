package dao

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/mi991203/SchoolManagement/deploy/database/migrations"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Open(dsn string) (*gorm.DB, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, fmt.Errorf("SCHOOL_DB_DSN is required")
	}
	cfg, e := mysqlDriver.ParseDSN(dsn)
	if e != nil {
		return nil, fmt.Errorf("invalid database configuration")
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 5 * time.Second
	}
	cfg.ParseTime = true
	cfg.Loc = time.UTC
	cfg.MultiStatements = false
	return gorm.Open(mysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent), NowFunc: func() time.Time { return time.Now().UTC() }})
}
func Check(db *gorm.DB) error {
	var n int64
	e := db.Raw("SELECT COUNT(*) FROM schema_migrations WHERE version = 1 AND dirty = FALSE AND checksum = ?", checksum()).Scan(&n).Error
	if e != nil || n != 1 {
		return fmt.Errorf("database migration required or dirty/checksum mismatch")
	}
	return nil
}
func checksum() string {
	b, _ := migrations.Files.ReadFile("000001_init.up.sql")
	return fmt.Sprintf("%x", sha256.Sum256(b))
}
func Migrate(ctx context.Context, db *gorm.DB, down bool) error {
	raw, e := db.DB()
	if e != nil {
		return e
	}
	c, e := raw.Conn(ctx)
	if e != nil {
		return e
	}
	defer c.Close()
	var lock int
	if e = c.QueryRowContext(ctx, "SELECT GET_LOCK('school_schema_migrations', 10)").Scan(&lock); e != nil || lock != 1 {
		return fmt.Errorf("migration lock unavailable")
	}
	defer c.ExecContext(context.Background(), "SELECT RELEASE_LOCK('school_schema_migrations')")
	_, e = c.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS schema_migrations(version BIGINT PRIMARY KEY, checksum CHAR(64) NOT NULL, dirty BOOLEAN NOT NULL)")
	if e != nil {
		return e
	}
	var sum string
	var dirty bool
	e = c.QueryRowContext(ctx, "SELECT checksum,dirty FROM schema_migrations WHERE version=1").Scan(&sum, &dirty)
	exists := e == nil
	if e != nil && e != sql.ErrNoRows {
		return e
	}
	if exists && (dirty || sum != checksum()) {
		return fmt.Errorf("dirty migration or checksum mismatch: manual repair required")
	}
	if !down && exists {
		return nil
	}
	if down && !exists {
		return nil
	}
	_, e = c.ExecContext(ctx, "INSERT INTO schema_migrations(version,checksum,dirty) VALUES(1,?,TRUE) ON DUPLICATE KEY UPDATE dirty=TRUE", checksum())
	if e != nil {
		return e
	}
	name := "up"
	if down {
		name = "down"
	}
	b, e := migrations.Files.ReadFile("000001_init." + name + ".sql")
	if e != nil {
		return e
	}
	for _, statement := range strings.Split(string(b), ";") {
		if strings.TrimSpace(statement) == "" {
			continue
		}
		if _, e = c.ExecContext(ctx, statement); e != nil {
			return fmt.Errorf("migration failed; dirty state retained")
		}
	}
	if down {
		_, e = c.ExecContext(ctx, "DELETE FROM schema_migrations WHERE version=1")
	} else {
		_, e = c.ExecContext(ctx, "UPDATE schema_migrations SET dirty=FALSE WHERE version=1")
	}
	return e
}
