# 来源记录

[English](PROVENANCE.en.md)

本仓库于 2026-07-16 从 `dark2momo/loop-exchange-protocol` 拆分，保留了原始文件的 Git 作者与时间信息。

- Source repository: `git@github.com:dark2momo/loop-exchange-protocol.git`
- Source commit: `00b5a9f0284f74071136b191cb7cb297c98cc06b` (`feat: release git-like public alpha`)
- Original paths: `pkg/provider/file.go`, `pkg/engine/filesystem.go`
- Split tag: `split-source-2026-07-16`

随后，实现被调整为依赖 `github.com/loop-exchange-protocol/go-sdk`，并作为独立的 `file@v1` 和 `filesystem@v1` Provider module 发布。来源标签只用于记录历史，不构成兼容性保证。
