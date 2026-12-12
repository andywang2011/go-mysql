# go-mysql

Thin, testable MySQL client wrapper built on GORM.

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

Runnable, compile-checked examples live in the `example_test.go` files and render on pkg.go.dev: see `ExampleNewDB`, `ExampleNewDBWithRetry` and the other `Example*` functions. Examples that need a live server are compiled but not run.

## License

MIT — see [LICENSE](LICENSE).
