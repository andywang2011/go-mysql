package mysql

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	drivermysql "github.com/go-sql-driver/mysql"
)

func TestRetryManager_execute_successFirstAttempt(t *testing.T) {
	rm := newRetryManager(DefaultRetryConfig())
	rm.sleep = func(context.Context, time.Duration) error { return nil }
	calls := 0
	err := rm.execute(context.Background(), func(context.Context) error {
		calls++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("calls = %d", calls)
	}
}

func TestRetryManager_execute_exhausted(t *testing.T) {
	rm := newRetryManager(RetryConfig{
		MaxAttempts:  3,
		InitialDelay: time.Millisecond,
		MaxDelay:     time.Millisecond,
		Multiplier:   2,
	})
	rm.sleep = func(context.Context, time.Duration) error { return nil }
	wantErr := errors.New("fail")
	err := rm.execute(context.Background(), func(context.Context) error {
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("err = %v", err)
	}
}

func TestRetryManager_execute_contextCanceled(t *testing.T) {
	rm := newRetryManager(DefaultRetryConfig())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := rm.execute(ctx, func(context.Context) error { return errors.New("x") })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
}

func TestRetryManager_jitterRange(t *testing.T) {
	rm := newRetryManager(DefaultRetryConfig())
	delay := 100 * time.Millisecond
	j := rm.jitter(delay)
	if j < 80*time.Millisecond || j > 120*time.Millisecond {
		t.Fatalf("jitter out of range: %s", j)
	}
}

func TestPermanentServerErrorsAreNotRetried(t *testing.T) {
	o := defaultOpener()
	calls := 0
	o.newDB = func(context.Context, Config) (DB, error) {
		calls++
		return nil, fmt.Errorf("mysql open: %w", &drivermysql.MySQLError{Number: 1045, Message: "Access denied"})
	}
	cfg := Config{Address: "db:3306", Database: "d", Retry: RetryConfig{MaxAttempts: 5, InitialDelay: time.Millisecond}}
	_, err := o.withRetry(context.Background(), cfg)
	if err == nil || calls != 1 {
		t.Fatalf("calls=%d err=%v: access denied must stop after one attempt", calls, err)
	}
	var me *drivermysql.MySQLError
	if !errors.As(err, &me) {
		t.Fatalf("the cause must stay inspectable: %v", err)
	}

	calls = 0
	o.newDB = func(context.Context, Config) (DB, error) {
		calls++
		return nil, errors.New("connection refused")
	}
	_, _ = o.withRetry(context.Background(), cfg)
	if calls != 5 {
		t.Fatalf("a transient error must use all attempts, got %d", calls)
	}
}

func TestRetryErrorCountsRealAttempts(t *testing.T) {
	o := defaultOpener()
	o.newDB = func(context.Context, Config) (DB, error) {
		return nil, fmt.Errorf("open: %w", &drivermysql.MySQLError{Number: 1045, Message: "denied"})
	}
	cfg := Config{Address: "db:3306", Database: "d", Retry: RetryConfig{MaxAttempts: 5, InitialDelay: time.Millisecond}}
	_, err := o.withRetry(context.Background(), cfg)
	if err == nil || !strings.Contains(err.Error(), "after 1 attempt(s)") {
		t.Fatalf("a permanent error stopped after one attempt, got: %v", err)
	}
}
