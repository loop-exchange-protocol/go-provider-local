# 仓库指南

[English](AGENTS.en.md) | **中文主版本**

本仓库仅实验性实现 Go `file@v1` 和 `filesystem@v1` Provider。它们不注入官方 CLI，也不属于 Git-only Production MVP。

- Provider 接口和协议数据类型应保留在 `go-sdk`，不要在本仓库重复定义。
- 不要在本仓库增加 Engine 或 CLI 行为。
- 保持 Component root 对 Core 不透明；File/Filesystem 是 leaf Provider，收到 nested child context 必须失败，不得重复拥有或打包 child subtree。
- Public alpha 仅接受可信 Artifact，但写入前仍必须校验所有 archive 路径和软链接。
- 不得将机器本地绝对路径序列化为可移植 Artifact 状态。
- 行为变更必须增加 Provider 级往返测试和恶意输入测试。
- 中文文档为主，并维护对应的 `.en.md` 英文版。
- 提交前运行 `go test ./...`、`go test -race ./...` 和 `go vet ./...`。
- 使用 Conventional Commits，并保留贡献者署名。
