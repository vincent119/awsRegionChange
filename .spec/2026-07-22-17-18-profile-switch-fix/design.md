# AWS Profile 切換修正設計

## 現況

目前程式將 Bubble Tea UI 輸出到 stderr，並在使用者按 Enter 選擇 profile 後，將 export 指令輸出到 stdout。

此設計符合 shell function 使用方式，因為 stdout 可以被 command substitution 接收：

```zsh
exports="$(awsRegionChange)"
```

修正前另有 env 檔輸出機制，預設寫入：

```text
~/.aws/aws-region-change.env
```

此機制會產生取消選擇時套用舊 profile 的風險，因此本次修正移除主流程中的 env 檔寫入。

## 核心決策

主要切換機制改為 stdout first：

- TUI 畫面維持輸出到 stderr。
- 成功選擇時，stdout 輸出 export 指令。
- 取消選擇時，stdout 不輸出任何內容。
- shell function 只 eval 本次執行的 stdout。

env 檔機制不再作為推薦或主流程：

- README 不再提供 env 檔整合方式。
- 程式成功選擇時只輸出 stdout。
- 程式取消選擇時不輸出 stdout，因此 shell function 不會套用舊 profile。

## Shell function 設計

建議 README 改為：

```zsh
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

## 取消行為

程式內部以 `selected` 判斷是否完成選擇：

- `selected = -1` 代表未選擇。
- 按 Enter 時才將 `selected` 設為目前 `cursor`。
- 按 `q` 或 `Ctrl+C` 時不應輸出 export 指令。

因 env 檔主流程已移除，未選擇時只需維持 stdout 空白，避免 wrapper 套用任何 profile。

## Profile 解析設計

解析 `~/.aws/config` 時應以 section 為主：

- `[default]` 解析為 profile 名稱 `default`。
- `[profile dev]` 解析為 profile 名稱 `dev`。
- section 內若有 `region`，記錄該 region。
- section 沒有 `region` 時仍加入 profile，region 可為空字串或顯示為未設定。

## 相容性

- 保留 stdout export 格式，讓既有 `eval "$(awsRegionChange)"` 使用者可繼續使用。
- README 統一建議 binary 名稱為 `awsRegionChange`。
- 不修改使用者的 AWS config 或 credentials。
