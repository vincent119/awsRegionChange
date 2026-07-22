# Changelog / 變更紀錄

此專案遵循語意化版本概念記錄重要變更。

This project records notable changes using semantic versioning concepts.

## v0.1.1 - 2026-07-22

### Added / 新增

- 中英文 README。
- Bilingual README.
- 額外環境變數 YAML 設定，支援依 AWS Profile 輸出 `VAULT_ADDR` 等變數。
- Extra environment YAML configuration for profile-specific variables such as `VAULT_ADDR`.
- TUI 內建額外 env 表單式編輯器。
- Built-in TUI form editor for extra env entries.
- macOS Homebrew Cask、Windows Scoop 與 Linux/Windows/macOS GoReleaser artifacts。
- macOS Homebrew Cask, Windows Scoop, and Linux/Windows/macOS GoReleaser artifacts.

### Changed / 變更

- Profile 切換改用 stdout export，避免取消時套用舊 env 檔。
- Profile switching now uses stdout exports to avoid applying stale env files after cancellation.
- 內建主題配色與 current row 對比已優化。
- Built-in theme palettes and current-row contrast were improved.

### Fixed / 修正

- 沒有 `region` 的 profile 仍會出現在列表中。
- Profiles without `region` are still shown in the list.
- Homebrew 發布改用 Cask 並加入 macOS quarantine 清除 hook。
- Homebrew release now uses Cask with a macOS quarantine removal hook.
