# AWS Region Change

[English](Readme.md)

互動式 AWS Profile 與 Region 切換工具，使用 Go、Bubble Tea 與 Lipgloss 開發。

## 功能特色

- TUI 介面，可在終端機中用鍵盤快速操作。
- 使用上下鍵快速切換 AWS Profile。
- 依據 `AWS_PROFILE` 標示目前使用中的 profile。
- 透過可被 `eval` 套用的 export 指令整合 shell。
- 支援依 profile 同步切換 `VAULT_ADDR` 等額外環境變數。
- 內建主題：`catppuccin`、`dracula`、`nord`、`gruvbox`。

## 安裝

### 從原始碼編譯

```bash
git clone <repository-url>
cd awsRegionChange
go build -o awsRegionChange
```

### 安裝到系統路徑

```bash
go install
```

或手動複製編譯後的執行檔：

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

## 使用方式

### 基本用法

```bash
awsRegionChange
```

直接執行只會輸出 export 指令。因為子行程無法直接修改父層 shell 的環境變數，若要讓目前 shell 生效，請使用下方 shell function。

### Shell 函數整合

請加入 `~/.zshrc` 或 `~/.bashrc`：

```bash
awsRegion() {
  if ! command -v awsRegionChange >/dev/null 2>&1; then
    echo "awsRegionChange not found. Please build/install it first."
    return 1
  fi

  local exports
  exports="$(awsRegionChange)"
  local exit_code=$?

  if [[ $exit_code -ne 0 ]]; then
    return $exit_code
  fi

  if [[ -n "$exports" ]]; then
    eval "$exports"
  fi
}
```

重新載入 shell 設定：

```bash
source ~/.zshrc  # 或 source ~/.bashrc
```

## 主題設定

使用環境變數指定主題：

```bash
export AWS_REGION_CHANGE_THEME="dracula"
```

可選主題：

- `catppuccin`：柔和高對比配色
- `dracula`：高辨識度暗色配色
- `nord`：冷色系低干擾配色
- `gruvbox`：溫暖復古配色

在 TUI 中按 `t` 可切換主題，選擇會儲存到：

```text
~/.aws/aws-region-change-pref.json
```

自訂主題檔案：

```text
~/.aws/aws-region-change-theme.json
```

範例：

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

## 額外環境變數

如果某些環境變數需要隨 AWS Profile 一起切換，可以建立 YAML 設定檔：

```text
~/.aws/aws-region-change-env.yaml
```

範例：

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

```bash
export VAULT_ADDR="https://vault-dev.example.com"
```

YAML 檔不存在時不影響 AWS Profile 切換。設定檔路徑可透過環境變數覆蓋：

```bash
export AWS_REGION_CHANGE_EXTRA_ENV_FILE="$HOME/.config/aws-region-change/env.yaml"
```

此 YAML 應只放非機密設定，例如 `VAULT_ADDR`、`TF_WORKSPACE`、`KUBE_NAMESPACE`。不要放 token、密碼、API key 或 AWS secret。

## TUI 操作

Profile 列表畫面：

- `↑/↓` 或 `k/j`：移動游標
- `Enter`：選擇 Profile 並套用
- `e`：管理目前 Profile 的額外 env
- `t`：切換主題
- `q` 或 `Ctrl+C`：退出

額外 env 管理畫面：

- `↑/↓` 或 `k/j`：移動 env 游標
- `a`：新增 env
- `Enter`：編輯目前 env
- `d`：刪除目前 env
- `s`：寫入 YAML
- `Esc`：放棄未儲存變更並返回

新增或編輯 env 時：

- `Tab`：切換 `name` 與 `value` 欄位
- `Enter`：確認欄位；在 `value` 欄位會完成編輯
- `Esc`：取消本次新增或修改

程式會以結構化方式讀寫 YAML，但不保證保留 YAML 註解。

## AWS 設定檔格式

程式讀取 `~/.aws/config`，支援標準格式與簡寫 section：

```ini
[default]
region = us-east-1

[profile dev]
region = ap-northeast-1

[project-alpha-prod-profile]
region = us-west-2
```

`[profile dev]` 會對應到 `AWS_PROFILE=dev`。

## 環境變數

| 變數 | 說明 | 預設值 |
|---|---|---|
| `AWS_REGION_CHANGE_EXTRA_ENV_FILE` | 額外 env YAML 路徑 | `~/.aws/aws-region-change-env.yaml` |
| `AWS_REGION_CHANGE_THEME` | 主題名稱 | `catppuccin` |

## 發布

GoReleaser 會產生 macOS、Linux、Windows artifacts，並更新 Homebrew Cask 與 Scoop manifest。

## 依賴套件

- [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- [Lipgloss](https://github.com/charmbracelet/lipgloss)
- [yaml.v3](https://gopkg.in/yaml.v3)

## 授權

MIT License

## 作者

Vincent
