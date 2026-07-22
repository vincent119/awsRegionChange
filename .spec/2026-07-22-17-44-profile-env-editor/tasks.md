# Profile Env 表單式編輯任務

## 實作任務

- [x] T001 新增 TUI mode 狀態，區分 profile list、env list、env edit。
- [x] T002 在 profile list 加入 `e` 快捷鍵進入 env list。
- [x] T003 進入 env list 時載入 YAML extra env 設定。
- [x] T004 env list 僅顯示目前 profile 的 env 項目。
- [x] T005 env list 支援上下移動游標。
- [x] T006 env list 支援 `a` 新增 env。
- [x] T007 env list 支援 Enter 編輯目前 env。
- [x] T008 env list 支援 `d` 刪除目前 env。
- [x] T009 env list 支援 `s` 儲存 YAML。
- [x] T010 env list 支援 `Esc` 放棄未儲存變更並返回 profile list。
- [x] T011 env edit 表單支援 `name` 與 `value` 欄位。
- [x] T012 env edit 表單支援欄位切換。
- [x] T013 env edit 表單支援取消本次編輯。
- [x] T014 env edit 表單完成時驗證 env key。
- [x] T015 env edit 表單完成時驗證同 profile 內不得重複 env key。
- [x] T016 YAML 儲存時保留其他 profile 設定。
- [x] T017 YAML 檔不存在時建立父目錄與新檔案。
- [x] T018 儲存失敗時顯示錯誤並停留在 env list。
- [x] T019 README 更新 TUI 操作說明。

## 測試任務

- [x] T020 新增 env key 驗證測試。
- [x] T021 新增重複 env key 驗證測試。
- [x] T022 新增更新單一 profile 且保留其他 profile 的測試。
- [x] T023 新增 YAML 檔不存在時建立設定的測試。
- [x] T024 新增 env list 新增項目的 model update 測試。
- [x] T025 新增 env list 刪除項目的 model update 測試。
- [x] T026 新增 env edit 取消不修改 list 的測試。
- [x] T027 執行 `go test ./...`。
- [x] T028 執行 `go vet ./...`。

## 文件任務

- [x] T029 README 說明在 profile list 按 `e` 管理 env。
- [x] T030 README 說明 env list 快捷鍵。
- [x] T031 README 說明按 `s` 才會寫入 YAML。
- [x] T032 README 說明按 `Esc` 會放棄未儲存變更。
- [x] T033 README 說明不保證保留 YAML 註解。

## 驗收任務

- [x] T034 可從 profile list 進入 `project-alpha-dev-profile` 的 env list。
- [x] T035 可新增 `VAULT_ADDR` 並儲存到 YAML。
- [x] T036 可修改 `VAULT_ADDR` 並儲存到 YAML。
- [x] T037 可刪除 `VAULT_ADDR` 並儲存到 YAML。
- [x] T038 按 `Esc` 取消時 YAML 不變。
- [x] T039 儲存後重新進入 env list 可看到最新資料。
- [x] T040 所有測試與靜態檢查通過。
