package mysql_test

import (
	"context"
	"fmt"
	"time"

	"github.com/andywang2011/go-mysql"
)

// Connect with exponential-backoff retries (needs a reachable MySQL, so it is
// compiled but not run).
func ExampleNewDBWithRetry() {
	cfg := mysql.Config{
		Address:      "127.0.0.1:3306",
		Username:     "root",
		Password:     "secret",
		Database:     "app",
		MaxIdleConns: 10,
		MaxOpenConns: 50,
		Retry: mysql.RetryConfig{
			MaxAttempts:  5,
			InitialDelay: 200 * time.Millisecond,
			MaxDelay:     2 * time.Second,
			Multiplier:   2,
		},
	}
	db, err := mysql.NewDBWithRetry(context.Background(), cfg)
	if err != nil {
		fmt.Println("unavailable:", err)
		return
	}
	defer func() { _ = db.Close() }()
	fmt.Println("connected")
}
