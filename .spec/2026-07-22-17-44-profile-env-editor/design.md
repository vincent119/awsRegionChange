# Profile Env 表單式編輯設計

## 設計概覽

新增 TUI 編輯模式，讓使用者針對目前游標所在 profile 管理額外環境變數。UI 不直接編輯 YAML 原文，而是操作結構化 list。

模式分為：

- `profileListMode`：既有 profile 選擇畫面。
- `envListMode`：目前 profile 的 env list 管理畫面。
- `envEditMode`：新增或修改單筆 env 的表單畫面。

## 入口

在 profile 列表中：

- `e`：進入目前游標所在 profile 的 env 管理畫面。
- `Enter`：維持既有行為，選擇 profile 並輸出 export。
- `q` 或 `Ctrl+C`：退出。

## Env list 畫面

畫面內容：

```text
Edit env for project-alpha-dev-profile

  VAULT_ADDR = https://vault-dev.example.com
  TF_WORKSPACE = project-alpha-dev

a add  Enter edit  d delete  s save  Esc back
```

操作：

- `up` / `k`：上一筆 env。
- `down` / `j`：下一筆 env。
- `a`：新增 env，進入 `envEditMode`。
- `Enter`：編輯目前 env，進入 `envEditMode`。
- `d`：刪除目前 env，只更新記憶體狀態。
- `s`：儲存 YAML。
- `Esc`：放棄未儲存變更，返回 profile list。

## Env edit 表單

表單欄位：

- `name`
- `value`

操作：

- `Tab`：切換欄位。
- `Enter`：確認欄位或完成表單。
- `Esc`：取消本次新增或修改，返回 env list。

表單完成時先驗證：

- `name` 不可空白。
- `name` 必須符合 `^[A-Za-z_][A-Za-z0-9_]*$`。
- 同一個 profile 內不可有重複 `name`。
- `value` 可為空字串，但需明確儲存為空值。

## YAML 寫入策略

YAML 檔案路徑沿用額外 env 設定：

```text
~/.aws/aws-region-change-env.yaml
```

可由下列環境變數覆蓋：

```text
AWS_REGION_CHANGE_EXTRA_ENV_FILE
```

儲存時流程：

1. 讀取現有 YAML。
2. 若檔案不存在，建立空設定。
3. 更新目前 profile 的 env list。
4. 保留其他 profile 的 env list。
5. 寫回 YAML。

第一版不保證保留 YAML 註解。若需要保留註解，需改用 AST 層級處理，另開規格。

## 資料模型

沿用 YAML list 結構：

```go
type ExtraEnvConfig struct {
	Profiles map[string][]ExtraEnv `yaml:"profiles"`
}

type ExtraEnv struct {
	Name  string `yaml:"name"`
	Value string `yaml:"value"`
}
```

TUI model 建議新增：

```go
type viewMode int

const (
	profileListMode viewMode = iota
	envListMode
	envEditMode
)
```

並新增狀態：

```go
mode             viewMode
envCursor        int
editingEnvIndex  int
envDraftName     string
envDraftValue    string
envDirty         bool
envError         string
extraEnvConfig   ExtraEnvConfig
```

## 儲存與取消

- 進入 env list 時載入 YAML 至記憶體。
- 新增、修改、刪除只改記憶體狀態並標記 `envDirty`。
- 按 `s` 才寫入 YAML。
- 按 `Esc` 返回 profile list 時，丟棄未儲存變更。
- 若儲存失敗，停留在 env list 並顯示錯誤。

## 安全性

- 不遮蔽 value，因第一版定位為非 secret env 管理。
- README 需提醒不要把 token、密碼、API key 放入 YAML。
- 寫入前驗證 env key，避免產生不可 eval 或危險的 export。

## 與 profile 切換的關係

env 編輯功能不會自動切換 profile。使用者儲存 env 後回到 profile list，再按 Enter 選擇 profile 時，才會輸出 AWS env 與額外 env。
