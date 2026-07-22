# AWS Profile 切換修正任務

## 實作任務

- [x] T001 統一 README 中的 binary 名稱為 `awsRegionChange`。
- [x] T002 將 README 的 shell function 改為直接讀 stdout 並 eval。
- [x] T003 移除 README 中推薦使用 env 檔的流程，或標示為相容模式。
- [x] T004 檢查 `main.go` 取消選擇時是否保持 stdout 空白。
- [x] T005 若保留 env 檔，新增取消選擇時清空 env 檔的處理。不保留 env 檔，改由 stdout 單一路徑處理。
- [x] T006 改善 `loadProfiles()`，讓沒有 `region` 的 profile 仍被列出。
- [x] T007 調整列表顯示，讓 region 空值不造成混淆。

## 測試任務

- [x] T008 新增 `loadProfiles()` 測試，覆蓋 `[default]`。
- [x] T009 新增 `loadProfiles()` 測試，覆蓋 `[profile dev]`。
- [x] T010 新增沒有 `region` 的 profile 解析測試。
- [x] T011 新增 export 輸出格式測試，確認可被 zsh `eval`。
- [x] T012 新增取消選擇不輸出 export 的測試。
- [x] T013 執行 `go test ./...`。
- [x] T014 執行 `go vet ./...`。

## 文件任務

- [x] T015 README 說明子行程無法直接修改父層 shell 環境變數。
- [x] T016 README 明確說明必須透過 shell function 才能影響目前 shell。
- [x] T017 README 補充取消操作不會切換 profile。
- [x] T018 README 更新安裝、使用、Homebrew 指令的一致性。

## 驗收任務

- [x] T019 在 macOS zsh 使用 shell function 選擇 profile 後，`echo $AWS_PROFILE` 顯示新 profile。
- [x] T020 在 macOS zsh 開啟工具後按 `q`，`AWS_PROFILE` 保持原值。
- [x] T021 使用沒有 region 的 profile 時，列表仍可看到該 profile。
- [x] T022 所有測試與靜態檢查通過。
