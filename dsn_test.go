package mysql

import (
	"strings"
	"testing"
	"time"

	drivermysql "github.com/go-sql-driver/mysql"
)

func TestBuildDSN_override(t *testing.T) {
	full := "user:pass@tcp(proxy.internal:3306)/app?charset=utf8mb4"
	cfg := Config{DSN: full, Address: "ignored", Database: "ignored"}
	if got := BuildDSN(cfg); got != full {
		t.Fatalf("got %q", got)
	}
}

func TestBuildDSN_escapesSpecialPassword(t *testing.T) {
	cfg := Config{
		Address:    "127.0.0.1:3306",
		Database:   "app",
		Username:   "u",
		Password:   "p@ss:word",
		TimeoutSec: 10,
	}
	got := BuildDSN(cfg)
	if !strings.Contains(got, "@tcp(127.0.0.1:3306)/app") {
		t.Fatalf("unexpected host: %s", got)
	}
	if strings.Contains(got, "p%40ss") {
		t.Fatalf("password must not use net/url encoding: %s", got)
	}
	if !strings.Contains(got, "loc=UTC") {
		t.Fatalf("expected default loc=UTC: %s", got)
	}
}

func TestBuildDSN_locationOverride(t *testing.T) {
	cfg := Config{
		Address:  "127.0.0.1:3306",
		Database: "app",
		Username: "u",
		Password: "p",
		Location: "Local",
	}
	got := BuildDSN(cfg)
	if !strings.Contains(got, "loc=Local") {
		t.Fatalf("expected loc=Local: %s", got)
	}
}

func TestBuildDSN_passwordWithAsterisk(t *testing.T) {
	cfg := Config{
		Address:    "127.0.0.1:3306",
		Database:   "demo",
		Username:   "root",
		Password:   "j**2*kb999999999",
		TimeoutSec: 10,
	}
	got := BuildDSN(cfg)
	if strings.Contains(got, "%2A") {
		t.Fatalf("asterisk must not be URL-encoded: %s", got)
	}
	if !strings.Contains(got, "j**2*kb999999999") {
		t.Fatalf("password missing in dsn: %s", got)
	}
}

func TestConfig_Validate_dsnOnly(t *testing.T) {
	cfg := Config{DSN: "user:pass@tcp(proxy:3306)/db?parseTime=true&tls=true"}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	if cfg.MaxOpenConns != defaultMaxOpenConns {
		t.Fatalf("MaxOpenConns = %d", cfg.MaxOpenConns)
	}
}

func TestReadWriteTimeoutsReachTheDSN(t *testing.T) {
	dsn := BuildDSN(Config{Address: "db:3306", Username: "u", Password: "p", Database: "d", ReadTimeout: 7 * time.Second, WriteTimeout: 9 * time.Second})
	parsed, err := drivermysql.ParseDSN(dsn)
	if err != nil || parsed.ReadTimeout != 7*time.Second || parsed.WriteTimeout != 9*time.Second {
		t.Fatalf("parsed=%+v err=%v", parsed, err)
	}
	c := Config{Address: "db:3306", Database: "d", ReadTimeout: -1}
	if c.Validate() == nil {
		t.Fatal("negative timeout accepted")
	}
}
