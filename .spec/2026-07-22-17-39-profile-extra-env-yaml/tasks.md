# Profile 額外環境變數 YAML 設定任務

## 實作任務

- [x] T001 新增 YAML 解析依賴，優先使用正式 YAML parser。
- [x] T002 新增 `ExtraEnvConfig` 資料模型。
- [x] T003 新增預設設定檔路徑 `~/.aws/aws-region-change-env.yaml`。
- [x] T004 支援 `AWS_REGION_CHANGE_EXTRA_ENV_FILE` 覆蓋設定檔路徑。
- [x] T005 新增讀取 YAML 設定檔的函式。
- [x] T006 YAML 檔不存在時回傳空設定且不報錯。
- [x] T007 YAML 格式錯誤時回傳錯誤。
- [x] T008 新增 env key 驗證，僅允許 `^[A-Za-z_][A-Za-z0-9_]*$`。
- [x] T009 修改 export 產生邏輯，合併 AWS 變數與 profile 額外 env。
- [x] T010 額外 env 依 YAML list 順序輸出。
- [x] T011 profile 沒有額外 env 時維持既有 AWS export 輸出。
- [x] T012 錯誤發生時避免輸出部分 export。
- [x] T013 同一個 profile 內重複 env key 時回傳錯誤。

## 測試任務

- [x] T014 新增 YAML 解析成功測試。
- [x] T015 新增 YAML 檔不存在測試。
- [x] T016 新增 YAML 格式錯誤測試。
- [x] T017 新增 profile 精準匹配測試。
- [x] T018 新增 profile 無額外 env 測試。
- [x] T019 新增 env key 合法性測試。
- [x] T020 新增 env key 不合法時回傳錯誤測試。
- [x] T021 新增額外 env 輸出順序測試。
- [x] T022 新增 `VAULT_ADDR` export 輸出測試。
- [x] T023 新增重複 env key 錯誤測試。
- [x] T024 執行 `go test ./...`。
- [x] T025 執行 `go vet ./...`。

## 文件任務

- [x] T026 README 新增「額外環境變數設定」章節。
- [x] T027 README 加入 `~/.aws/aws-region-change-env.yaml` 範例。
- [x] T028 README 使用 `VAULT_ADDR` 作為主要範例。
- [x] T029 README 說明 YAML 檔不存在時不影響 AWS profile 切換。
- [x] T030 README 說明不應在 YAML 放 secrets。
- [x] T031 README 補充 `AWS_REGION_CHANGE_EXTRA_ENV_FILE`。

## 驗收任務

- [x] T032 選擇 `project-alpha-dev-profile` 時 stdout 包含 `VAULT_ADDR`。
- [x] T033 選擇未設定額外 env 的 profile 時仍可正常輸出 AWS 變數。
- [x] T034 YAML 檔不存在時仍可正常切換 profile。
- [x] T035 YAML 格式錯誤時不輸出部分 export。
- [x] T036 不合法 env key 不會被輸出。
- [x] T037 所有測試與靜態檢查通過。
