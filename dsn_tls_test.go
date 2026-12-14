package mysql

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"strings"
	"testing"
	"time"

	drivermysql "github.com/go-sql-driver/mysql"
)

func structured() Config {
	return Config{Address: "db.internal:3306", Username: "app", Password: "s3cret", Database: "app"}
}

func testCA(t *testing.T) string {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "db-ca"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageCertSign, BasicConstraintsValid: true, IsCA: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

func TestStructuredDSN_DefaultsToTLS(t *testing.T) {
	cfg := structured()
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	got := BuildDSN(cfg)
	if !strings.Contains(got, "tls=true") {
		t.Fatalf("default structured DSN is not encrypted: %s", got)
	}
	parsed, err := drivermysql.ParseDSN(got)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.TLS == nil || parsed.TLS.InsecureSkipVerify {
		t.Fatalf("default TLS must verify the server: %+v", parsed.TLS)
	}
}

func TestStructuredDSN_ExplicitModes(t *testing.T) {
	cfg := structured()
	cfg.TLSMode = TLSSkipVerify
	if got := BuildDSN(cfg); !strings.Contains(got, "tls=skip-verify") {
		t.Fatalf("skip-verify: %s", got)
	}
	cfg.TLSMode = TLSDisabled
	if got := BuildDSN(cfg); strings.Contains(got, "tls=") {
		t.Fatalf("disabled must not add tls=: %s", got)
	}
}

func TestStructuredDSN_CAModes(t *testing.T) {
	ca := testCA(t)
	for _, mode := range []TLSMode{TLSRequired, TLSVerifyCA} {
		cfg := structured()
		cfg.TLSMode, cfg.TLSCA = mode, ca
		if err := cfg.Validate(); err != nil {
			t.Fatalf("%s: %v", mode, err)
		}
		dsn := BuildDSN(cfg)
		parsed, err := drivermysql.ParseDSN(dsn)
		if err != nil {
			t.Fatalf("%s: driver cannot use the DSN (is the TLS config registered?): %v: %s", mode, err, dsn)
		}
		if parsed.TLS == nil || parsed.TLS.RootCAs == nil || parsed.TLS.InsecureSkipVerify && mode == TLSRequired {
			t.Fatalf("%s: TLS config does not carry the CA / verification: %+v", mode, parsed.TLS)
		}
	}
}

func TestValidate_TLSModeErrors(t *testing.T) {
	cfg := structured()
	cfg.TLSMode = TLSVerifyCA
	if err := cfg.Validate(); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("verify-ca without CA: %v", err)
	}
	cfg = structured()
	cfg.TLSMode = "bogus"
	if err := cfg.Validate(); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("unknown mode: %v", err)
	}
	cfg = structured()
	cfg.TLSMode, cfg.TLSCA = TLSRequired, "not pem"
	if err := cfg.Validate(); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("garbage CA: %v", err)
	}
}

func TestValidate_RawDSNUnsafeOptions(t *testing.T) {
	bad := []string{
		"app:s3cret@tcp(db:3306)/app?allowAllFiles=true&tls=skip-verify",
		"app:s3cret@tcp(db:3306)/app?allowAllFiles=true",
		"app:s3cret@tcp(db:3306)/app?allowCleartextPasswords=true&tls=true",
		"app:s3cret@tcp(db:3306)/app?tls=skip-verify",
	}
	for _, dsn := range bad {
		cfg := Config{DSN: dsn}
		if err := cfg.Validate(); !errors.Is(err, ErrInvalidConfig) {
			t.Errorf("%s: Validate = %v, want ErrInvalidConfig", dsn, err)
		} else if strings.Contains(err.Error(), "s3cret") {
			t.Errorf("error leaks the password: %v", err)
		}
		cfg = Config{DSN: dsn, AllowUnsafeDSN: true}
		if err := cfg.Validate(); err != nil {
			t.Errorf("%s with AllowUnsafeDSN: %v", dsn, err)
		}
	}
	good := Config{DSN: "app:s3cret@tcp(db:3306)/app?tls=true&parseTime=true"}
	if err := good.Validate(); err != nil {
		t.Fatalf("safe DSN rejected: %v", err)
	}
	malformed := Config{DSN: "app:s3cret@tcp(db:3306"}
	if err := malformed.Validate(); !errors.Is(err, ErrInvalidConfig) || strings.Contains(err.Error(), "s3cret") {
		t.Fatalf("malformed DSN: %v", err)
	}
}

func TestStructuredDSN_KeepsDriverDefaults(t *testing.T) {
	cfg := structured()
	got := BuildDSN(cfg)
	if strings.Contains(got, "checkConnLiveness=false") {
		t.Fatalf("driver default checkConnLiveness=true was turned off: %s", got)
	}
	parsed, err := drivermysql.ParseDSN(got)
	if err != nil {
		t.Fatal(err)
	}
	if !parsed.CheckConnLiveness {
		t.Fatalf("CheckConnLiveness = false in %s", got)
	}
	if !parsed.ParseTime || !strings.Contains(got, "charset=utf8mb4") || !strings.Contains(got, "loc=UTC") {
		t.Fatalf("existing options lost: %s", got)
	}
}

func TestVerifyCA_ChecksChainButNotHostname(t *testing.T) {
	caKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	caTmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "db-ca"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageCertSign, BasicConstraintsValid: true, IsCA: true,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTmpl, caTmpl, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	caCert, _ := x509.ParseCertificate(caDER)
	leafKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	leafTmpl := &x509.Certificate{
		SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "some-other-host"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	leafDER, err := x509.CreateCertificate(rand.Reader, leafTmpl, caCert, &leafKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}

	leafCert, err := x509.ParseCertificate(leafDER)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(caCert)
	cfg := verifyCAConfig(pool)
	// The check must run on every handshake, including resumed sessions, so it
	// lives in VerifyConnection (VerifyPeerCertificate is skipped on resumption).
	if cfg.VerifyConnection == nil {
		t.Fatal("verify-ca must verify the chain in VerifyConnection")
	}
	state := func(certs ...*x509.Certificate) tls.ConnectionState {
		return tls.ConnectionState{PeerCertificates: certs}
	}
	if err := cfg.VerifyConnection(state(leafCert, caCert)); err != nil {
		t.Fatalf("chain signed by the CA rejected: %v", err)
	}
	if err := cfg.VerifyConnection(state()); err == nil {
		t.Fatal("empty chain accepted")
	}
	if err := verifyCAConfig(x509.NewCertPool()).VerifyConnection(state(leafCert)); err == nil {
		t.Fatal("certificate from an unknown CA accepted")
	}
}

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

func TestStructuredWeakTLSNeedsOptInOffHost(t *testing.T) {
	for _, mode := range []TLSMode{TLSSkipVerify, TLSDisabled} {
		base := Config{Address: "db.example:3306", Database: "d", TLSMode: mode}
		if err := base.Validate(); !errors.Is(err, ErrInvalidConfig) {
			t.Errorf("%s toward a remote host was accepted: %v", mode, err)
		}
		opted := base
		opted.AllowUnsafeDSN = true
		if err := opted.Validate(); err != nil {
			t.Errorf("%s with AllowUnsafeDSN: %v", mode, err)
		}
		local := Config{Address: "127.0.0.1:3306", Database: "d", TLSMode: mode}
		if err := local.Validate(); err != nil {
			t.Errorf("%s on loopback: %v", mode, err)
		}
	}
}
