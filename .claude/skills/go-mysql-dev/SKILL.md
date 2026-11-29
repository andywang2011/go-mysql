---
name: go-mysql-dev
description: >-
  Modify, extend, or fix the go-mysql library (GORM wrapper with mockable DB
  interface, DSN, retry). Use when the user asks to change go-mysql itself —
  pool/DSN/retry/error mapping, DB interface — or when a defect is found while
  using it. Not for writing demo repository code.
---

# go-mysql 库开发

事实以 [CLAUDE.md](../../../CLAUDE.md) 为单一事实源；通用规范见 [docs/GO_LIBS.md](../../../../docs/GO_LIBS.md)。

## Hard rules

- `DB` 接口方法集是全部 demo repository 的依赖面：增删方法 = 破坏性 → CHANGELOG + major + 列调用方影响。
- 无 viper / env / Fatal / 单例；失败返回 error；TLS 优先；密码禁入日志/错误信息。
- 提醒人打 tag；不碰应用侧 go.mod。

## 流程

1. 读 [doc.go](../../../doc.go) + `go doc .`；grep demo repository 确认接口用法。
2. 实现 + 测试（sqlmock/gorm mock；构造成败、DSN 边界、重试、错误分类）。
3. 同步 doc.go / example_test.go / CHANGELOG.md。
4. `go build ./... && go test ./...`。
5. 提醒打 tag。

## Done checklist

- [ ] DB 接口变更已评估 demo 影响
- [ ] 无敏感信息进日志/错误
- [ ] CHANGELOG / example 已同步；已提醒打 tag
