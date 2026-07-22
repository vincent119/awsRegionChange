# Profile Env 表單式編輯需求

## 背景

工具將支援透過 YAML 設定 profile 對應的額外環境變數。使用者希望不要手動編輯 YAML，而是在 TUI 中針對目前選到的 AWS profile 管理 env list，由程式負責讀寫 YAML。

## 問題

- 手動編輯 YAML 容易出現縮排或格式錯誤。
- 使用者在 profile 列表中已經選到目標 profile，應可直接管理該 profile 的額外 env。
- 額外 env 需要支援新增、修改、刪除與儲存。
- UI 不應變成完整文字編輯器，否則複雜度與錯誤處理成本過高。

## 目標

- 在 TUI 中提供 profile 對應 env list 的表單式管理。
- 編輯範圍限定在目前選到的 profile。
- 使用者可新增、修改、刪除 env 項目。
- 儲存時由程式寫入 `~/.aws/aws-region-change-env.yaml`。
- YAML 檔不存在時可自動建立。
- 不合法 env key 不得儲存。
- 使用者取消編輯時不得改動 YAML。

## 非目標

- 不提供完整 YAML 原文編輯器。
- 不保證保留 YAML 註解。
- 不支援 secret 管理。
- 不支援多檔合併。
- 不支援遠端設定同步。

## 使用情境

### 新增 `VAULT_ADDR`

1. 使用者在 profile 列表停在 `project-alpha-dev-profile`。
2. 按 `e` 進入 env 編輯畫面。
3. 按 `a` 新增 env。
4. 輸入 `name = VAULT_ADDR`。
5. 輸入 `value = https://vault-dev.example.com`。
6. 按 `s` 儲存。
7. YAML 寫入 `project-alpha-dev-profile` 的 env list。

### 修改既有 env

1. 使用者進入 `project-alpha-dev-profile` 的 env 編輯畫面。
2. 游標移到 `VAULT_ADDR`。
3. 按 Enter 編輯。
4. 修改 value。
5. 按 `s` 儲存。

### 刪除 env

1. 使用者進入 env 編輯畫面。
2. 游標移到要刪除的 env。
3. 按 `d` 刪除。
4. 按 `s` 儲存。

## 驗收條件

- profile 列表按 `e` 可進入目前 profile 的 env 管理畫面。
- env 管理畫面只顯示目前 profile 的 env list。
- 可新增 `VAULT_ADDR` 並儲存到 YAML。
- 可修改既有 env value 並儲存到 YAML。
- 可刪除 env 並儲存到 YAML。
- 按 `Esc` 取消返回時，不寫入 YAML。
- env key 不合法時顯示錯誤且不能儲存。
- YAML 檔不存在時，儲存會建立檔案與父目錄。
- `go test ./...` 與 `go vet ./...` 通過。
