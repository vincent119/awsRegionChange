# AWS Region Change

互動式 AWS Profile 與 Region 切換工具，使用 Go、Bubble Tea 與 Lipgloss 開發。

Interactive AWS Profile and Region switcher built with Go, Bubble Tea, and Lipgloss.

## 功能特色 / Features

- **TUI 介面 / TUI interface**：在終端機中以鍵盤快速操作。
- **快速切換 / Fast switching**：使用上下鍵選擇 AWS Profile。
- **目前狀態標示 / Current profile marker**：啟動時標示目前 `AWS_PROFILE`。
- **Shell 整合 / Shell integration**：輸出可由 shell `eval` 套用的 export 指令。
- **額外 env / Extra env**：可依 profile 同步切換 `VAULT_ADDR` 等非 AWS 環境變數。
- **內建主題 / Built-in themes**：支援 `catppuccin`、`dracula`、`nord`、`gruvbox`。

## 安裝 / Installation

### 從原始碼編譯 / Build from source

```bash
git clone <repository-url>
cd awsRegionChange
go build -o awsRegionChange
```

### 安裝到系統路徑 / Install to PATH

```bash
go install
```

或手動複製編譯後的執行檔：

Or copy the built binary manually:

```bash
sudo cp awsRegionChange /usr/local/bin/
```

### Homebrew (macOS / Linux)

```zsh
brew tap vincent119/tap
brew install --cask awsregionchange
```

### Scoop (Windows)

```powershell
scoop bucket add vincent119 https://github.com/vincent119/scoop-bucket
scoop install awsRegionChange
```

## 使用方式 / Usage

### 基本用法 / Basic usage

```bash
awsRegionChange
```

直接執行只會輸出 export 指令。因為子行程無法直接修改父層 shell 的環境變數，若要讓目前 shell 生效，請使用下方 shell function。

Running the binary directly only prints export commands. To update the current shell, use the shell function below.

### Shell 函數整合 / Shell function

請加入 `~/.zshrc` 或 `~/.bashrc`：

Add this to `~/.zshrc` or `~/.bashrc`:

```bash
awsRegion() {
  if ! command -v awsRegionChange >/dev/null 2>&1; then
    echo "awsRegionChange not found. Please build/install it first."
    return 1
  fi

  local exports
  exports="$(awsRegionChange)"
  local status=$?

  if [[ $status -ne 0 ]]; then
    return $status
  fi

  if [[ -n "$exports" ]]; then
    eval "$exports"
  fi
}
```

重新載入 shell 設定：

Reload your shell configuration:

```bash
source ~/.zshrc  # or source ~/.bashrc
```

## 主題設定 / Themes

使用環境變數指定主題：

Select a theme with an environment variable:

```bash
export AWS_REGION_CHANGE_THEME="dracula"
```

可選主題 / Available themes:

- `catppuccin`：柔和高對比配色 / soft high-contrast palette
- `dracula`：高辨識度暗色配色 / recognizable dark palette
- `nord`：冷色系低干擾配色 / low-noise cool palette
- `gruvbox`：溫暖復古配色 / warm retro palette

在 TUI 中按 `t` 可切換主題，選擇會儲存到：

Press `t` in the TUI to cycle themes. The selected theme is saved to:

```text
~/.aws/aws-region-change-pref.json
```

自訂主題檔案：

Custom theme file:

```text
~/.aws/aws-region-change-theme.json
```

範例 / Example:

```json
{
  "mytheme": {
    "name": "mytheme",
    "cursor_fg": "#000000",
    "cursor_bg": "#00ff00",
    "selected_line_fg": "#ffffff",
    "selected_line_bg": "#0000ff",
    "current_mark_fg": "#ff00ff",
    "title_fg": "#ffff00"
  }
}
```

## 額外環境變數 / Extra environment variables

如果某些環境變數需要隨 AWS Profile 一起切換，可以建立 YAML 設定檔：

Create this YAML file if extra environment variables should change with the selected AWS Profile:

```text
~/.aws/aws-region-change-env.yaml
```

範例 / Example:

```yaml
profiles:
  project-alpha-dev-profile:
    - name: VAULT_ADDR
      value: https://vault-dev.example.com

  project-alpha-staging-profile:
    - name: VAULT_ADDR
      value: https://vault-staging.example.com

  project-alpha-prod-profile:
    - name: VAULT_ADDR
      value: https://vault-prod.example.com
```

選擇 `project-alpha-dev-profile` 時，程式會額外輸出：

When `project-alpha-dev-profile` is selected, the tool also prints:

```bash
export VAULT_ADDR="https://vault-dev.example.com"
```

YAML 檔不存在時不影響 AWS Profile 切換。設定檔路徑可透過環境變數覆蓋：

Missing YAML files do not affect AWS Profile switching. Override the path with:

```bash
export AWS_REGION_CHANGE_EXTRA_ENV_FILE="$HOME/.config/aws-region-change/env.yaml"
```

此 YAML 應只放非機密設定，例如 `VAULT_ADDR`、`TF_WORKSPACE`、`KUBE_NAMESPACE`。不要放 token、密碼、API key 或 AWS secret。

Only store non-secret values such as `VAULT_ADDR`, `TF_WORKSPACE`, or `KUBE_NAMESPACE`. Do not store tokens, passwords, API keys, or AWS secrets.

## TUI 操作 / TUI controls

Profile 列表畫面：

Profile list:

- `↑/↓` 或 `k/j`：移動游標 / move cursor
- `Enter`：選擇 Profile 並套用 / select profile and apply
- `e`：管理目前 Profile 的額外 env / edit extra env for current profile
- `t`：切換主題 / cycle theme
- `q` 或 `Ctrl+C`：退出 / quit

額外 env 管理畫面：

Extra env editor:

- `↑/↓` 或 `k/j`：移動 env 游標 / move env cursor
- `a`：新增 env / add env
- `Enter`：編輯目前 env / edit selected env
- `d`：刪除目前 env / delete selected env
- `s`：寫入 YAML / save YAML
- `Esc`：放棄未儲存變更並返回 / discard unsaved changes and return

新增或編輯 env 時：

When adding or editing env:

- `Tab`：切換 `name` 與 `value` 欄位 / switch between `name` and `value`
- `Enter`：確認欄位；在 `value` 欄位會完成編輯 / confirm field; completes edit on `value`
- `Esc`：取消本次新增或修改 / cancel current add or edit

程式會以結構化方式讀寫 YAML，但不保證保留 YAML 註解。

The tool writes structured YAML and does not preserve YAML comments.

## AWS 設定檔格式 / AWS config format

程式讀取 `~/.aws/config`，支援標準格式與簡寫 section：

The tool reads `~/.aws/config` and supports both standard and shorthand sections:

```ini
[default]
region = us-east-1

[profile dev]
region = ap-northeast-1

[project-alpha-prod-profile]
region = us-west-2
```

`[profile dev]` 會對應到 `AWS_PROFILE=dev`。

`[profile dev]` maps to `AWS_PROFILE=dev`.

## 環境變數 / Environment variables

| 變數 / Variable | 說明 / Description | 預設值 / Default |
|---|---|---|
| `AWS_REGION_CHANGE_EXTRA_ENV_FILE` | 額外 env YAML 路徑 / extra env YAML path | `~/.aws/aws-region-change-env.yaml` |
| `AWS_REGION_CHANGE_THEME` | 主題名稱 / theme name | `catppuccin` |

## 發布 / Release

GoReleaser 會產生 macOS、Linux、Windows artifacts，並更新 Homebrew Cask 與 Scoop manifest。

GoReleaser builds macOS, Linux, and Windows artifacts, and updates Homebrew Cask plus Scoop manifests.

## 依賴套件 / Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- [Lipgloss](https://github.com/charmbracelet/lipgloss)
- [yaml.v3](https://gopkg.in/yaml.v3)

## 授權 / License

MIT License

## 作者 / Author

Vincent
