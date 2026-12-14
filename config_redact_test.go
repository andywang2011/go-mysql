package mysql

import (
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestConfigStringMasksSecrets(t *testing.T) {
	c := Config{Address: "db:3306", Username: "app", Password: "s3cr3t-pw", DSN: "app:dsn-pw-77@tcp(db:3306)/x"}
	for _, got := range []string{c.String(), fmt.Sprintf("%v", c), fmt.Sprintf("%+v", c), fmt.Sprintf("%#v", c), fmt.Sprintf("%v", &c)} {
		for _, secret := range []string{"s3cr3t-pw", "dsn-pw-77"} {
			if strings.Contains(got, secret) {
				t.Fatalf("secret %q leaked: %s", secret, got)
			}
		}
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
