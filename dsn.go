package mysql

import (
	"time"

	drivermysql "github.com/go-sql-driver/mysql"
)

// BuildDSN returns the connection string: cfg.DSN when set, otherwise driver-native escaping.
// The structured form is encrypted by default (see Config.TLSMode).
func BuildDSN(cfg Config) string {
	if cfg.DSN != "" {
		return cfg.DSN
	}
	timeout := time.Duration(cfg.TimeoutSec) * time.Second
	if timeout <= 0 {
		timeout = time.Duration(defaultTimeoutSec) * time.Second
	}
	loc := cfg.Location
	if loc == "" {
		loc = "UTC"
	}
	// NewConfig keeps the driver defaults (CheckConnLiveness, MaxAllowedPacket, native passwords).
	c := drivermysql.NewConfig()
	c.User = cfg.Username
	c.Passwd = cfg.Password
	c.Net = "tcp"
	c.Addr = cfg.Address
	c.DBName = cfg.Database
	c.Params = map[string]string{"charset": "utf8mb4", "loc": loc}
	c.ParseTime = true
	c.Timeout = timeout
	c.ReadTimeout = cfg.ReadTimeout
	c.WriteTimeout = cfg.WriteTimeout
	if cfg.MaxAllowedPacket > 0 {
		c.MaxAllowedPacket = cfg.MaxAllowedPacket
	}
	c.TLSConfig = cfg.driverTLSName()
	return c.FormatDSN()
}
