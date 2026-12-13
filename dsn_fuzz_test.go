package mysql

import "testing"

func FuzzBuildDSN(f *testing.F) {
	f.Add("127.0.0.1:3306", "u", "p@ss:/?", "app", "")
	f.Add("", "", "", "", "user:pass@tcp(h:3306)/db")
	f.Fuzz(func(t *testing.T, addr, user, pass, db, dsn string) {
		got := BuildDSN(Config{Address: addr, Username: user, Password: pass, Database: db, DSN: dsn})
		if dsn != "" && got != dsn {
			t.Fatalf("explicit DSN must be used as-is: got %q want %q", got, dsn)
		}
	})
}
