# LXP Go Local Provider

[English](README.en.md) | **中文主版本**

[![CI](https://github.com/loop-exchange-protocol/go-provider-local/actions/workflows/ci.yml/badge.svg)](https://github.com/loop-exchange-protocol/go-provider-local/actions/workflows/ci.yml)

Loop Exchange Protocol（LXP）的实验性 Go 本地内容 Provider。仓库提供两个独立的 v1 contract：

- `file@v1`：导入、物化并嵌入单个普通文件。
- `filesystem@v1`：把一个目录树导出为可移植的嵌入式 tar payload，并安全恢复文件、目录及相对软链接。

本仓库只实现 Provider，不包含 LXP Engine 或 CLI。接口、Artifact 类型和 CAS Store 来自 [`go-sdk`](https://github.com/loop-exchange-protocol/go-sdk)。

发布 module 依赖明确的 `go-sdk v0.x` alpha 版本，不包含本地 `replace`；相邻仓库开发由上层 `go.work` 组合。

这两个 Provider 不注入官方 CLI，也不属于 Git-only Production MVP；当前生产样例和 conformance claim 只覆盖 `git@v1`。

## 使用

```go
import (
    localprovider "github.com/loop-exchange-protocol/go-provider-local"
    "github.com/loop-exchange-protocol/go-sdk/pkg/provider"
)

providers := []provider.Provider{
    localprovider.NewFile(),
    localprovider.NewFilesystem(),
}
```

两个 Provider 目前仅支持 `embedded` distribution，并且都是 leaf Provider：收到 nested child context 时在 Plan、Materialize、Export 与 Restore 明确失败，避免把 child subtree 重复归属或打包。`filesystem@v1` 还会拒绝绝对软链接、逃逸 Component root 的软链接和路径穿越 archive entry。

Public alpha 仅支持来自可信发布者的 Artifact；这些路径校验不构成对恶意 Artifact 的完整安全沙箱。

## 开发

```bash
go test ./...
go test -race ./...
go vet ./...
```

公开 alpha 的 `v1` contract 不承诺向后兼容；协议变更需与主协议仓和 `go-sdk` 同步。

## 来源

本仓库从 LXP public-alpha monorepo 按实现边界拆分而来。历史来源与切分点见 [PROVENANCE.md](PROVENANCE.md)。

许可证见 [LICENSE](LICENSE)。
