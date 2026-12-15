package mysql

import (
	"context"
	"errors"
	"testing"

	"gorm.io/gorm"
)

func TestMysqlDB_GORM_nilReceiver(t *testing.T) {
	var d *mysqlDB
	if d.GORM() != nil {
		t.Fatal("expected nil")
	}
}

func TestMysqlDB_implementsDB(t *testing.T) {
	var _ DB = (*mysqlDB)(nil)
}

func TestMysqlDB_GORM_nonNilReceiver(t *testing.T) {
	g := &gorm.DB{}
	d := &mysqlDB{gormDB: g}
	if d.GORM() != g {
		t.Fatal("expected gorm pointer")
	}
	if d.GORM() != g {
		t.Fatal("expected gorm pointer from Gorm()")
	}
}

func TestMysqlDB_PingClose_nilReceiver(t *testing.T) {
	var d *mysqlDB
	if err := d.Ping(context.Background()); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("Ping on nil receiver: %v", err)
	}
	if err := d.Close(); err != nil {
		t.Fatalf("Close on nil receiver: %v", err)
	}
}

func TestMysqlDB_Ping_nil(t *testing.T) {
	var d *mysqlDB
	if err := d.Ping(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestFakeDB_Ping(t *testing.T) {
	f := &fakeDB{}
	if err := f.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
}

type fakeDB struct {
	closed bool
}

func (f *fakeDB) GORM() *gorm.DB             { return nil }
func (f *fakeDB) Ping(context.Context) error { return nil }
func (f *fakeDB) Close() error {
	f.closed = true
	return nil
}

var _ DB = (*fakeDB)(nil)

func TestFakeDB_Close(t *testing.T) {
	f := &fakeDB{}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if !f.closed {
		t.Fatal("expected closed")
	}
}
