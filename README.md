# go-mysql

Thin, testable MySQL client wrapper built on GORM.

[![Go Reference](https://pkg.go.dev/badge/github.com/andywang2011/go-mysql.svg)](https://pkg.go.dev/github.com/andywang2011/go-mysql)
[![test](https://github.com/andywang2011/go-mysql/actions/workflows/test.yml/badge.svg)](https://github.com/andywang2011/go-mysql/actions/workflows/test.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

## Install

```bash
go get github.com/andywang2011/go-mysql@latest
```

## Quick start

```go
import (
	"context"
	"fmt"

	"github.com/andywang2011/go-mysql"
)

cfg := mysql.ConfigDefault()
cfg.DSN = "user:pass@tcp(127.0.0.1:65530)/app?charset=utf8mb4&parseTime=true"

db, err := mysql.NewDB(context.Background(), cfg)
if err != nil {
	fmt.Println("unavailable")
	return
}
defer db.Close()
fmt.Println("ok")
```

## Examples

Runnable examples are the `Example*` functions in `example_test.go`; they compile and run with the test suite and render on [pkg.go.dev](https://pkg.go.dev/github.com/andywang2011/go-mysql#pkg-examples).

## License

MIT — see [LICENSE](LICENSE).
