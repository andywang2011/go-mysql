package mysql

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"log"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	gmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	glog "gorm.io/gorm/logger"
)

func validConfig() Config {
	return Config{
		Address:    "127.0.0.1:3306",
		Database:   "app",
		Username:   "u",
		Password:   "p",
		TimeoutSec: 1,
	}
}

func TestNewDB_invalid(t *testing.T) {
	cfg := Config{Address: "127.0.0.1:59999", Database: "x", Username: "u", Password: "p", TimeoutSec: 1}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	_, err := NewDB(context.Background(), cfg)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNewDB_openError(t *testing.T) {
	o := defaultOpener()
	o.openGorm = func(Config, glog.Interface) (*gorm.DB, error) {
		return nil, errors.New("open failed")
	}
	_, err := o.open(context.Background(), validConfig())
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNewDB_ormDBError(t *testing.T) {
	o := defaultOpener()
	o.openGorm = func(Config, glog.Interface) (*gorm.DB, error) {
		return &gorm.DB{}, nil
	}
	o.getSQLDB = func(*gorm.DB) (*sql.DB, error) {
		return nil, errors.New("db handle failed")
	}
	_, err := o.open(context.Background(), validConfig())
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNewDB_success(t *testing.T) {
	o := defaultOpener()

	orm, sqlDB, mock := mustTestGorm(t)
	mock.ExpectClose()
	o.openGorm = func(Config, glog.Interface) (*gorm.DB, error) {
		return orm, nil
	}
	cfg := validConfig()
	cfg.Logger = glog.Discard
	db, err := o.open(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if db == nil || db.GORM() == nil {
		t.Fatal("expected db")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestNewDBWithRetry_eventuallySuccess(t *testing.T) {
	o := defaultOpener()

	o.newDB = func(context.Context, Config) (DB, error) { return &fakeDB{}, nil }
	attempts := 0
	o.ping = func(context.Context, DB) error {
		attempts++
		if attempts < 2 {
			return errors.New("temporary ping error")
		}
		return nil
	}

	cfg := validConfig()
	cfg.Retry = RetryConfig{
		MaxAttempts:  3,
		InitialDelay: 1 * time.Millisecond,
		MaxDelay:     2 * time.Millisecond,
		Multiplier:   1.1,
	}
	db, err := o.withRetry(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if attempts != 2 {
		t.Fatalf("attempts = %d", attempts)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestNewDBWithRetry_exhausted(t *testing.T) {
	o := defaultOpener()

	o.newDB = func(context.Context, Config) (DB, error) { return &fakeDB{}, nil }
	o.ping = func(context.Context, DB) error {
		return errors.New("ping failed")
	}
	cfg := validConfig()
	cfg.Retry = RetryConfig{
		MaxAttempts:  2,
		InitialDelay: 1 * time.Millisecond,
		MaxDelay:     1 * time.Millisecond,
		Multiplier:   1,
	}
	_, err := o.withRetry(context.Background(), cfg)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNewDBWithRetry_openError(t *testing.T) {
	o := defaultOpener()
	o.newDB = func(context.Context, Config) (DB, error) { return nil, errors.New("open failed") }

	cfg := validConfig()
	cfg.Retry = RetryConfig{
		MaxAttempts:  2,
		InitialDelay: 1 * time.Millisecond,
		MaxDelay:     1 * time.Millisecond,
		Multiplier:   1,
	}
	_, err := o.withRetry(context.Background(), cfg)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestMysqlDB_Close_nil(t *testing.T) {
	var d *mysqlDB
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestMysqlDB_Close_dbError(t *testing.T) {
	d := &mysqlDB{gormDB: &gorm.DB{}}
	if err := d.Close(); err == nil {
		t.Fatal("expected error")
	}
}

func TestMysqlDB_Ping_success(t *testing.T) {
	sqlDB, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	if err != nil {
		t.Fatal(err)
	}
	mock.ExpectPing()
	mock.ExpectPing()
	orm, err := gorm.Open(gmysql.New(gmysql.Config{
		Conn:                      sqlDB,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	d := &mysqlDB{gormDB: orm}
	if err := d.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
	_ = sqlDB.Close()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestNewDBWithRetry_connectTimeout(t *testing.T) {
	o := defaultOpener()
	o.newDB = func(context.Context, Config) (DB, error) {
		time.Sleep(50 * time.Millisecond)
		return nil, errors.New("slow open")
	}
	cfg := validConfig()
	cfg.ConnectTimeout = 10 * time.Millisecond
	cfg.Retry = RetryConfig{
		MaxAttempts:  10,
		InitialDelay: 20 * time.Millisecond,
		MaxDelay:     20 * time.Millisecond,
		Multiplier:   1,
	}
	_, err := o.withRetry(context.Background(), cfg)
	if err == nil {
		t.Fatal("expected timeout/cancel error")
	}
}

func TestMysqlDB_Close_success(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	mock.ExpectClose()
	orm, err := gorm.Open(gmysql.New(gmysql.Config{
		Conn:                      sqlDB,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	d := &mysqlDB{gormDB: orm}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	_ = sqlDB.Close()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func mustTestGorm(t *testing.T) (*gorm.DB, *sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	orm, err := gorm.Open(gmysql.New(gmysql.Config{
		Conn:                      sqlDB,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	return orm, sqlDB, mock
}

func TestSlowThresholdIsUsed(t *testing.T) {
	var out bytes.Buffer
	l := newDefaultLogger(log.New(&out, "", 0), 50*time.Millisecond)
	l.Trace(context.Background(), time.Now().Add(-100*time.Millisecond), func() (string, int64) { return "SELECT 1", 1 }, nil)
	if !strings.Contains(out.String(), "SLOW SQL") {
		t.Fatalf("100ms query not reported with a 50ms threshold: %q", out.String())
	}
	out.Reset()
	l = newDefaultLogger(log.New(&out, "", 0), time.Hour)
	l.Trace(context.Background(), time.Now().Add(-100*time.Millisecond), func() (string, int64) { return "SELECT 1", 1 }, nil)
	if strings.Contains(out.String(), "SLOW SQL") {
		t.Fatalf("a 1h threshold must not report: %q", out.String())
	}
}

func TestGormConfigCarriesPerformanceOptions(t *testing.T) {
	gc := gormConfig(Config{}, glog.Discard)
	if gc.SkipDefaultTransaction || gc.PrepareStmt {
		t.Fatal("defaults must keep GORM's behaviour")
	}
	gc = gormConfig(Config{SkipDefaultTransaction: true, PrepareStmt: true}, glog.Discard)
	if !gc.SkipDefaultTransaction || !gc.PrepareStmt {
		t.Fatalf("options not passed to GORM: %+v", gc)
	}
}
