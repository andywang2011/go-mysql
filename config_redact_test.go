package mysql

import (
	"fmt"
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
