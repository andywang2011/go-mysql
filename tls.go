package mysql

import (
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"fmt"
	"net"

	drivermysql "github.com/go-sql-driver/mysql"
)

// effectiveTLSMode maps the empty value to the secure default.
func (c Config) effectiveTLSMode() TLSMode {
	if c.TLSMode == "" {
		return TLSRequired
	}
	return c.TLSMode
}

// validateStructuredTLS checks TLSMode and TLSCA for the structured (non-DSN) form.
func (c Config) validateStructuredTLS() error {
	// The structured form is as strict as the raw DSN: giving up server
	// verification or encryption toward another machine is an explicit opt-in.
	if mode := c.effectiveTLSMode(); (mode == TLSSkipVerify || mode == TLSDisabled) && !c.AllowUnsafeDSN && !loopbackAddr(c.Address) {
		return fmt.Errorf("%w: tls_mode %q toward a non-local host needs AllowUnsafeDSN", ErrInvalidConfig, mode)
	}
	switch mode := c.effectiveTLSMode(); mode {
	case TLSRequired, TLSSkipVerify, TLSDisabled:
		if c.TLSCA != "" && mode == TLSRequired {
			if _, err := parseCAPool(c.TLSCA); err != nil {
				return fmt.Errorf("%w: %w", ErrInvalidConfig, err)
			}
		}
	case TLSVerifyCA:
		if c.TLSCA == "" {
			return fmt.Errorf("%w: tls_mode %q requires tls_ca", ErrInvalidConfig, mode)
		}
		if _, err := parseCAPool(c.TLSCA); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidConfig, err)
		}
	default:
		return fmt.Errorf("%w: unknown tls_mode %q (use required, verify-ca, skip-verify or disabled)", ErrInvalidConfig, c.TLSMode)
	}
	return nil
}

// validateRawDSN rejects dangerous driver options in a ready-made DSN unless AllowUnsafeDSN is set.
func (c Config) validateRawDSN() error {
	parsed, err := drivermysql.ParseDSN(c.DSN)
	if err != nil {
		return fmt.Errorf("%w: dsn cannot be parsed: %w", ErrInvalidConfig, err)
	}
	if c.AllowUnsafeDSN {
		return nil
	}
	var unsafe []string
	if parsed.AllowAllFiles {
		unsafe = append(unsafe, "allowAllFiles")
	}
	if parsed.AllowCleartextPasswords {
		unsafe = append(unsafe, "allowCleartextPasswords")
	}
	if parsed.TLSConfig == "skip-verify" {
		unsafe = append(unsafe, "tls=skip-verify")
	}
	// A raw DSN is plaintext unless it says otherwise. Leaving the network is
	// only acceptable over TLS; "preferred" can be downgraded by an attacker.
	if parsed.Net != "unix" && !loopbackAddr(parsed.Addr) {
		switch parsed.TLSConfig {
		case "", "false", "preferred":
			unsafe = append(unsafe, "no tls (use tls=true, tls=<registered config>, or AllowUnsafeDSN on a trusted network)")
		}
	}
	if len(unsafe) > 0 {
		return fmt.Errorf("%w: dsn enables unsafe options %v; set AllowUnsafeDSN to accept them", ErrInvalidConfig, unsafe)
	}
	return nil
}

// loopbackAddr reports whether a host:port address is this machine.
func loopbackAddr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func parseCAPool(pemData string) (*x509.CertPool, error) {
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM([]byte(pemData)) {
		return nil, errors.New("tls_ca is not valid PEM")
	}
	return pool, nil
}

// driverTLSName returns the value for the DSN tls= parameter, registering a custom TLS config
// with the driver when a CA is involved. It returns "" for TLSDisabled.
func (c Config) driverTLSName() string {
	mode := c.effectiveTLSMode()
	switch mode {
	case TLSDisabled:
		return ""
	case TLSSkipVerify:
		return "skip-verify"
	case TLSVerifyCA:
		if pool, err := parseCAPool(c.TLSCA); err == nil {
			return registerTLS(mode, c.TLSCA, verifyCAConfig(pool))
		}
		return "true" // unparseable CA (Validate rejects it): fail closed, system roots only
	}
	if c.TLSCA != "" {
		if pool, err := parseCAPool(c.TLSCA); err == nil {
			cfg := &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: pool}
			if host, _, err := net.SplitHostPort(c.Address); err == nil {
				cfg.ServerName = host
			}
			return registerTLS(mode, c.TLSCA, cfg)
		}
	}
	return "true"
}

// verifyCAConfig verifies the certificate chain against pool but not the host name (MySQL verify-ca).
//
// The chain is checked in VerifyConnection rather than VerifyPeerCertificate:
// VerifyConnection runs on every handshake, including resumed sessions, so a
// resumed session cannot bypass the check.
func verifyCAConfig(pool *x509.CertPool) *tls.Config {
	return &tls.Config{
		MinVersion:         tls.VersionTLS12,
		RootCAs:            pool,
		InsecureSkipVerify: true, //nolint:gosec // G402: Go's built-in verification is replaced by VerifyConnection below; host name is intentionally not checked (verify-ca)
		VerifyConnection: func(cs tls.ConnectionState) error {
			certs := cs.PeerCertificates
			if len(certs) == 0 {
				return errors.New("mysql: server presented no certificate")
			}
			inter := x509.NewCertPool()
			for _, cert := range certs[1:] {
				inter.AddCert(cert)
			}
			_, err := certs[0].Verify(x509.VerifyOptions{Roots: pool, Intermediates: inter})
			return err
		},
	}
}

func registerTLS(mode TLSMode, ca string, cfg *tls.Config) string {
	sum := sha256.Sum256([]byte(string(mode) + "\x00" + ca))
	name := "go-mysql-" + hex.EncodeToString(sum[:8])
	if err := drivermysql.RegisterTLSConfig(name, cfg); err != nil {
		return "true"
	}
	return name
}
