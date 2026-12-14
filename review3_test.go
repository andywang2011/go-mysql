package mysql

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"strings"
	"testing"
	"time"

	drivermysql "github.com/go-sql-driver/mysql"
)

func TestRawDSNOffHostNeedsTLS(t *testing.T) {
	cases := []struct {
		dsn string
		ok  bool
	}{
		{"u:p@tcp(db.example:3306)/app", false},
		{"u:p@tcp(db.example:3306)/app?tls=preferred", false},
		{"u:p@tcp(db.example:3306)/app?tls=false", false},
		{"u:p@tcp(db.example:3306)/app?tls=true", true},
		{"u:p@tcp(127.0.0.1:3306)/app", true},
		{"u:p@tcp(localhost:3306)/app", true},
		{"u:p@unix(/var/run/mysqld/mysqld.sock)/app", true},
	}
	for _, tc := range cases {
		c := Config{DSN: tc.dsn}
		if err := c.Validate(); (err == nil) != tc.ok {
			t.Errorf("%s: err=%v, want ok=%v", tc.dsn, err, tc.ok)
		}
		c = Config{DSN: tc.dsn, AllowUnsafeDSN: true}
		if err := c.Validate(); err != nil {
			t.Errorf("%s with AllowUnsafeDSN: %v", tc.dsn, err)
		}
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

func TestInvalidLocationIsRejectedUpFront(t *testing.T) {
	c := Config{Address: "db:3306", Database: "d", Location: "Mars/Olympus"}
	if err := c.Validate(); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("err = %v", err)
	}
	c.Location = "Asia/Shanghai"
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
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

func TestPermanentServerErrorsAreNotRetried(t *testing.T) {
	calls := 0
	orig := newDBWithConfig
	defer func() { newDBWithConfig = orig }()
	newDBWithConfig = func(context.Context, Config) (DB, error) {
		calls++
		return nil, fmt.Errorf("mysql open: %w", &drivermysql.MySQLError{Number: 1045, Message: "Access denied"})
	}
	cfg := Config{Address: "db:3306", Database: "d", Retry: RetryConfig{MaxAttempts: 5, InitialDelay: time.Millisecond}}
	_, err := NewDBWithRetry(context.Background(), cfg)
	if err == nil || calls != 1 {
		t.Fatalf("calls=%d err=%v: access denied must stop after one attempt", calls, err)
	}
	var me *drivermysql.MySQLError
	if !errors.As(err, &me) {
		t.Fatalf("the cause must stay inspectable: %v", err)
	}

	calls = 0
	newDBWithConfig = func(context.Context, Config) (DB, error) {
		calls++
		return nil, errors.New("connection refused")
	}
	_, _ = NewDBWithRetry(context.Background(), cfg)
	if calls != 5 {
		t.Fatalf("a transient error must use all attempts, got %d", calls)
	}
}

func TestConfigNeverPrintsSecretsInSlog(t *testing.T) {
	c := Config{Address: "db:3306", Username: "app", Password: "pw-secret", DSN: "app:dsn-secret@tcp(db:3306)/x?tls=true"}
	var text, js strings.Builder
	slog.New(slog.NewTextHandler(&text, nil)).Info("c", "config", c)
	slog.New(slog.NewJSONHandler(&js, nil)).Info("c", "config", c)
	for _, out := range []string{fmt.Sprintf("%v %+v %#v", c, c, c), text.String(), js.String()} {
		if strings.Contains(out, "pw-secret") || strings.Contains(out, "dsn-secret") {
			t.Fatalf("secret leaked: %s", out)
		}
	}
}
