# AWS Profile 切換修正需求

## 背景

此工具以 Bubble Tea 提供互動式 AWS Profile 選擇介面，並輸出 `export` 指令讓 shell 套用 `AWS_PROFILE`、`AWS_REGION`、`AWS_DEFAULT_REGION`。

macOS 使用者通常透過 zsh function 呼叫此工具。因子行程無法直接修改父層 shell 環境變數，因此切換是否生效取決於 shell function 是否正確讀取工具輸出。

## 問題

目前文件與程式行為存在下列風險：

- README 中執行檔名稱同時出現 `awsRegion` 與 `awsRegionChange`，容易造成安裝名稱與 shell function 呼叫名稱不一致。
- shell function 依賴 `~/.aws/aws-region-change.env` 中介檔，使用者取消選擇時可能仍套用舊 profile。
- 程式取消時不會更新或清空 env 檔，舊檔狀態會殘留。
- AWS config 解析只收錄具有 `region` 欄位的 profile，沒有 region 的 SSO 或 assume-role profile 會被忽略。

## 目標

- macOS zsh 下透過 shell function 切換 profile 後，當前 shell 可正確套用新的 AWS 環境變數。
- 使用者按 `q` 或 `Ctrl+C` 取消時，不得套用舊 profile。
- README 中安裝、執行、shell function 的命令名稱一致。
- profile 列表應包含標準 AWS config section，避免只因缺少 `region` 就消失。

## 非目標

- 不改變 AWS CLI 原始設定檔內容。
- 不新增 secrets 或 credentials 管理能力。
- 不改寫成 Rust。
- 不新增非必要的大型架構或設定系統。

## 驗收條件

- `awsRegionChange` 成功選擇 profile 時，stdout 僅輸出可被 zsh `eval` 的 export 指令。
- 取消選擇時，stdout 為空，不會觸發 profile 切換。
- README 提供的 shell function 不依賴舊 env 檔也能完成切換。
- README 全文使用一致的 binary 名稱。
- `loadProfiles()` 可解析 `[default]` 與 `[profile name]`。
- 沒有 `region` 的 profile 仍能出現在列表中。
- `go test ./...` 與 `go vet ./...` 通過。
