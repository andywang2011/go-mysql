# go-mysql AI 开发上下文

> 单一事实源（中文）。`AGENTS.md` 是指向本文件的符号链接。
> monorepo 规则见 [../AGENTS.md](../AGENTS.md)；建库/发布规范见 [../docs/GO_LIBS.md](../docs/GO_LIBS.md)；职责索引见 [../GO_MODULES.md](../GO_MODULES.md)。

## 定位

- 独立 module `github.com/andywang2011/go-mysql`：GORM MySQL 包装，`DB` 接口便于 mock。
- 不依赖其他 go-*；消费方：全部 demo-* 的 repository 层（Required 基础设施）。
- 版本以 `git tag` / CHANGELOG 为准。

## Commands

```bash
go build ./... && go test ./...
go doc .
```

## API 概览（详见 doc.go / README）

| 入口 | 说明 |
|---|---|
| `NewDB(ctx, cfg Config) (DB, error)` | 构造 + ping；失败返回 error（禁 Fatal） |
| `NewDBWithRetry(ctx, cfg)` | 启动 connect/ping 指数退避重试 |
| `DB` 接口（db_iface.go） | 暴露 GORM 必要方法，业务 repository 依赖接口而非实现 |
| `dsn.go` / `errors.go` | DSN 组装、错误分类 |

约定：进程内共享一份 DB，shutdown 时 `Close`；repository 层所有查询 `WithContext(ctx)`。

## 设计约束（doc.go 为事实源）

- 调用方注入 `Config`（连接池参数在 Config）；无 viper / 不读环境变量 / 无 `log.Fatal` / 无包级单例。
- `New*` 返回 `DB` 接口；`mock_test.go` 提供 sqlmock/gorm mock。
- Secure defaults：结构化配置默认 TLS（`required`）；原始 `DSN` 跨机器必须带 TLS（回环/unix socket 例外，否则需 `AllowUnsafeDSN`）；密码与 DSN 不进日志（`String`/`GoString`/`LogValue`）。

## 改库规则

- 公共 API 破坏性变更（尤其 `DB` 接口方法集）→ CHANGELOG + major；接口方法增删会影响全部 demo repository，改前 grep 调用方。
- 行为变更 → CHANGELOG + 提醒人打 tag；不碰应用侧 go.mod、不加 replace。
- 测试：构造成败、DSN 边界、重试、错误分类；sqlite 内存库可作集成。
- README 仅四段；Quick start 与 `example_test.go` 逐字一致；导出标识符英文 godoc。

## 文档索引

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · example_test.go · [../docs/GO_LIBS.md](../docs/GO_LIBS.md)
