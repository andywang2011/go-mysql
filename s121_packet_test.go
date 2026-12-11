package mysql

import (
	"testing"

	drivermysql "github.com/go-sql-driver/mysql"
)

// S-121: the packet limit is configurable; zero keeps the driver default.
func TestS121_MaxAllowedPacket(t *testing.T) {
	base := Config{Address: "127.0.0.1:3306", Username: "u", Database: "d"}
	for set, want := range map[int]int{0: drivermysql.NewConfig().MaxAllowedPacket, 1 << 20: 1 << 20} {
		cfg := base
		cfg.MaxAllowedPacket = set
		parsed, err := drivermysql.ParseDSN(BuildDSN(cfg))
		if err != nil {
			t.Fatal(err)
		}
		if parsed.MaxAllowedPacket != want {
			t.Fatalf("MaxAllowedPacket(%d) = %d, want %d", set, parsed.MaxAllowedPacket, want)
		}
	}
}
