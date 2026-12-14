package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	glog "gorm.io/gorm/logger"
)

// mysqlDB wraps a GORM handle.
type mysqlDB struct {
	gormDB *gorm.DB
}

// Gorm returns the underlying GORM handle (nil-safe).
func (d *mysqlDB) Gorm() *gorm.DB {
	if d == nil {
		return nil
	}
	return d.gormDB
}

var (
	openGorm = func(cfg Config, logger glog.Interface) (*gorm.DB, error) {
		return gorm.Open(mysql.Open(BuildDSN(cfg)), &gorm.Config{Logger: logger})
	}
	getSQLDB        = safeGetSQLDB
	newDBWithConfig = NewDB
	pingSQLDB       = func(db DB, ctx context.Context) error {
		return db.Ping(ctx)
	}
)

func safeGetSQLDB(orm *gorm.DB) (sqlDB *sql.DB, err error) {
	if orm == nil {
		return nil, errors.New("mysql: gorm db is nil")
	}
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("mysql: gorm db handle panic: %v", r)
		}
	}()
	return orm.DB()
}

func applyPoolSettings(sqlDB *sql.DB, cfg Config) {
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	if cfg.ConnMaxIdleTime > 0 {
		sqlDB.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)
	}
}

// NewDB creates a MySQL connection without retry. ctx bounds the (blocking)
// open; on cancellation a connection that completes late is closed.
func NewDB(ctx context.Context, cfg Config) (DB, error) { //nolint:contextcheck // a nil ctx from legacy callers is tolerated and replaced by Background
	if ctx == nil {
		ctx = context.Background()
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	type result struct {
		db  DB
		err error
	}
	ch := make(chan result, 1)
	go func() {
		db, err := openDB(cfg)
		ch <- result{db: db, err: err}
	}()
	select {
	case r := <-ch:
		return r.db, r.err
	case <-ctx.Done():
		go func() {
			if r := <-ch; r.err == nil && r.db != nil {
				_ = r.db.Close()
			}
		}()
		return nil, ctx.Err()
	}
}

// newDefaultLogger reports slow queries and errors without parameter values,
// which may be passwords or personal data.
func newDefaultLogger(w glog.Writer, slow time.Duration) glog.Interface {
	if slow <= 0 {
		slow = defaultSlowThreshold
	}
	return glog.New(w, glog.Config{
		SlowThreshold:             slow,
		LogLevel:                  glog.Warn,
		IgnoreRecordNotFoundError: true,
		ParameterizedQueries:      true,
	})
}

func openDB(cfg Config) (DB, error) {
	logger := cfg.Logger
	if logger == nil {
		logger = newDefaultLogger(log.New(os.Stdout, "\r\n", log.LstdFlags), cfg.SlowThreshold)
	}
	orm, err := openGorm(cfg, logger)
	if err != nil {
		return nil, fmt.Errorf("mysql open: %w", err)
	}
	sqlDB, err := getSQLDB(orm)
	if err != nil {
		return nil, err
	}
	applyPoolSettings(sqlDB, cfg)
	return &mysqlDB{gormDB: orm}, nil
}

// NewDBWithRetry creates a MySQL connection with exponential-backoff retry.
// Retries and backoff stop when ctx is cancelled or Config.ConnectTimeout elapses.
func NewDBWithRetry(ctx context.Context, cfg Config) (DB, error) { //nolint:contextcheck // a nil ctx from legacy callers is tolerated and replaced by Background
	if ctx == nil {
		ctx = context.Background()
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if cfg.ConnectTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, cfg.ConnectTimeout)
		defer cancel()
	}
	rm := newRetryManager(cfg.Retry)
	var db DB
	var lastErr error
	err := rm.execute(ctx, func(ctx context.Context) error {
		opened, openErr := newDBWithConfig(ctx, cfg)
		if openErr != nil {
			lastErr = openErr
			return markPermanent(openErr)
		}
		if pingErr := pingSQLDB(opened, ctx); pingErr != nil {
			_ = opened.Close()
			lastErr = pingErr
			return markPermanent(pingErr)
		}
		db = opened
		return nil
	})
	if err != nil {
		if lastErr == nil {
			lastErr = err
		}
		return nil, fmt.Errorf("mysql connect retry failed after %d attempts: %w", cfg.Retry.MaxAttempts, lastErr)
	}
	return db, nil
}

// Ping checks database reachability.
func (d *mysqlDB) Ping(ctx context.Context) error {
	if d == nil || d.gormDB == nil {
		return ErrInvalidConfig
	}
	sqlDB, err := getSQLDB(d.gormDB)
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

// Close closes the underlying SQL connection pool.
func (d *mysqlDB) Close() error {
	if d == nil || d.gormDB == nil {
		return nil
	}
	sqlDB, err := getSQLDB(d.gormDB)
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
