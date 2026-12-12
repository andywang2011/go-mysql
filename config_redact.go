package mysql

import (
	"fmt"
)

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
