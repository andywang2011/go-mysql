package mysql

import (
	"fmt"
	"log/slog"
	"time"

	glog "gorm.io/gorm/logger"
)

// Config holds MySQL connection and pool settings.
type Config struct {
	// Address is host:port (often a proxy VIP). Ignored for DSN building when DSN is set.
	Address string
	// Username is the MySQL user (ignored when DSN is set).
	Username string
	// Password is the MySQL password (ignored when DSN is set).
	Password string
	// Database is the default schema name (required when DSN is empty).
	Database string
	// DSN when non-empty is used as-is (proxy/cloud ready-made DSN); Address/Username may still be set for logging.
	DSN string
	// TLSMode selects transport encryption for the structured (non-DSN) form. Empty means TLSRequired.
	TLSMode TLSMode
	// TLSCA is the PEM root CA used by TLSRequired (optional, replaces system roots) and TLSVerifyCA (required).
	TLSCA string
	// AllowUnsafeDSN permits allowAllFiles, allowCleartextPasswords, a raw DSN
	// without TLS, and tls=skip-verify. In the structured form it permits
	// TLSSkipVerify and TLSDisabled toward a host that is not this machine.
	AllowUnsafeDSN bool
	// MaxAllowedPacket is the largest packet in bytes the driver sends; 0 keeps the driver default
	// (64 MiB). Match the server's max_allowed_packet. Ignored when DSN is set.
	// Like Location, TimeoutSec, ReadTimeout and WriteTimeout it is part of the
	// DSN: with a raw DSN, put it in the DSN string.
	MaxAllowedPacket int
	// Location is the MySQL DSN loc parameter for time.Time scans (default "UTC").
	// Prefer UTC for storage consistency; set to "Local" only when migrating legacy data.
	Location string

	// MaxIdleConns is the maximum idle connections in the pool.
	MaxIdleConns int
	// MaxOpenConns is the maximum open connections in the pool.
	MaxOpenConns int
	// TimeoutSec is the DSN timeout parameter in seconds.
	TimeoutSec int
	// SlowThreshold logs queries slower than this duration via GORM.
	SlowThreshold time.Duration

	// ConnMaxLifetime is the maximum lifetime of a pooled connection (default 5m).
	ConnMaxLifetime time.Duration
	// ConnMaxIdleTime closes idle connections after this duration (0 = driver default).
	ConnMaxIdleTime time.Duration
	// ConnectTimeout bounds startup connect+retry when > 0.
	ConnectTimeout time.Duration

	// ReadTimeout and WriteTimeout bound a single read or write on the
	// connection (the driver's readTimeout / writeTimeout). Zero means none.
	// Without them a half-open connection can hang a query that has no
	// context deadline forever; TimeoutSec only bounds dialing.
	ReadTimeout  time.Duration
	WriteTimeout time.Duration

	// SkipDefaultTransaction turns off GORM's implicit transaction around every
	// create, update and delete (one BEGIN and one COMMIT round trip each).
	// Turn it on when writes are single statements and you manage transactions
	// yourself. Default false, which keeps GORM's behaviour.
	SkipDefaultTransaction bool
	// PrepareStmt caches prepared statements per connection (GORM PrepareStmt).
	// It saves parsing on hot queries; mind the server's max_prepared_stmt_count.
	PrepareStmt bool

	// Retry controls exponential-backoff during connect.
	Retry RetryConfig
	// Logger is an optional GORM logger; nil falls back to default warn logger.
	Logger glog.Interface
}

// TLSMode is the transport-encryption mode for the structured connection settings.
type TLSMode string

const (
	// TLSRequired encrypts the connection and verifies the server certificate and host name (default).
	TLSRequired TLSMode = "required"
	// TLSVerifyCA encrypts and verifies the certificate chain against TLSCA but not the host name.
	TLSVerifyCA TLSMode = "verify-ca"
	// TLSSkipVerify encrypts without verifying the server (protects only against passive sniffing).
	TLSSkipVerify TLSMode = "skip-verify"
	// TLSDisabled sends everything in cleartext; it must be chosen explicitly.
	TLSDisabled TLSMode = "disabled"
)

const (
	defaultTimeoutSec      = 20
	defaultSlowThreshold   = time.Second
	defaultMaxOpenConns    = 50
	defaultMaxIdleConns    = 10
	defaultConnMaxLifetime = 5 * time.Minute
)

// RetryConfig controls exponential-backoff retry behavior during connect.
type RetryConfig struct {
	// MaxAttempts is the total number of attempts (including the first).
	MaxAttempts int
	// InitialDelay is the first backoff pause.
	InitialDelay time.Duration
	// MaxDelay caps exponential backoff.
	MaxDelay time.Duration
	// Multiplier scales delay after each failed attempt.
	Multiplier float64
}

// ConfigDefault returns pool and timeout defaults; Address/Database/DSN must still be set before use.
func ConfigDefault() Config {
	return Config{
		TimeoutSec:      defaultTimeoutSec,
		SlowThreshold:   defaultSlowThreshold,
		MaxOpenConns:    defaultMaxOpenConns,
		MaxIdleConns:    defaultMaxIdleConns,
		ConnMaxLifetime: defaultConnMaxLifetime,
		Retry:           DefaultRetryConfig(),
	}
}

// DefaultRetryConfig returns production-safe retry defaults.
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxAttempts:  3,
		InitialDelay: 100 * time.Millisecond,
		MaxDelay:     5 * time.Second,
		Multiplier:   2.0,
	}
}

// Validate validates config and fills compatible defaults in place.
func (c *Config) Validate() error {
	if c.DSN != "" {
		if err := c.validateRawDSN(); err != nil {
			return err
		}
	} else {
		if err := c.validateStructuredTLS(); err != nil {
			return err
		}
		if c.Address == "" {
			return fmt.Errorf("%w: address is required when dsn is empty", ErrInvalidConfig)
		}
		if c.Database == "" {
			return fmt.Errorf("%w: database is required when dsn is empty", ErrInvalidConfig)
		}
	}
	if c.Location != "" {
		if _, err := time.LoadLocation(c.Location); err != nil {
			return fmt.Errorf("%w: location %q: %w", ErrInvalidConfig, c.Location, err)
		}
	}
	if c.ReadTimeout < 0 || c.WriteTimeout < 0 {
		return fmt.Errorf("%w: read and write timeouts must not be negative", ErrInvalidConfig)
	}
	if c.TimeoutSec <= 0 {
		c.TimeoutSec = defaultTimeoutSec
	}
	if c.SlowThreshold <= 0 {
		c.SlowThreshold = defaultSlowThreshold
	}
	if c.MaxOpenConns <= 0 {
		c.MaxOpenConns = defaultMaxOpenConns
	}
	if c.MaxIdleConns <= 0 {
		c.MaxIdleConns = defaultMaxIdleConns
	}
	if c.ConnMaxLifetime <= 0 {
		c.ConnMaxLifetime = defaultConnMaxLifetime
	}
	if c.Retry.MaxAttempts <= 0 {
		c.Retry = DefaultRetryConfig()
	}
	if c.Retry.InitialDelay <= 0 {
		c.Retry.InitialDelay = DefaultRetryConfig().InitialDelay
	}
	if c.Retry.MaxDelay <= 0 {
		c.Retry.MaxDelay = DefaultRetryConfig().MaxDelay
	}
	if c.Retry.Multiplier <= 0 {
		c.Retry.Multiplier = DefaultRetryConfig().Multiplier
	}
	if c.Retry.MaxDelay < c.Retry.InitialDelay {
		c.Retry.MaxDelay = c.Retry.InitialDelay
	}
	return nil
}

const redactedValue = "***"

// maskSecret returns "" for an empty secret and "***" otherwise.
func maskSecret(s string) string {
	if s == "" {
		return ""
	}
	return redactedValue
}

// String formats the config for logs with secrets masked.
func (c Config) String() string {
	type plain Config // drops methods so Sprintf does not recurse
	p := plain(c)
	p.Password = maskSecret(p.Password)
	p.DSN = maskSecret(p.DSN)
	return fmt.Sprintf("mysql.Config%+v", p)
}

// GoString makes %#v safe as well.
func (c Config) GoString() string { return c.String() }

// LogValue implements slog.LogValuer so structured loggers, JSON handlers
// included, never print the password or the DSN.
func (c Config) LogValue() slog.Value { return slog.StringValue(c.String()) }
