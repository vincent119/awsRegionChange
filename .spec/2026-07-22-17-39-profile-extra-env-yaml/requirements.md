# Profile 額外環境變數 YAML 設定需求

## 背景

目前工具選擇 AWS profile 後，會輸出 `AWS_PROFILE`、`AWS_REGION`、`AWS_DEFAULT_REGION`。使用者實際工作時，一個 AWS profile 通常也代表某個專案與環境，例如：

```text
project-alpha-dev-profile
project-alpha-staging-profile
project-alpha-prod-profile
shared-network-profile
```

切換 AWS profile 時，使用者也希望同步切換其他非 AWS 環境變數，例如 `VAULT_ADDR`。

## 問題

- 現有工具只處理 AWS 相關環境變數。
- 多專案多環境的 profile 命名已存在，但沒有額外 env 對應機制。
- JSON 對手寫設定不夠友善，容易因逗號、引號或巢狀格式出錯。
- 額外 env 不能硬編碼在程式中，否則不同專案與環境無法維護。

## 目標

- 支援透過 YAML 檔案設定 profile 對應的額外環境變數。
- 選擇 profile 時，同步輸出 AWS 變數與該 profile 的額外變數。
- 沒有額外設定的 profile 仍可正常切換 AWS 變數。
- 額外 env 只允許安全的 shell 變數名稱，避免輸出不可 eval 的內容。
- 文件需清楚說明 YAML 路徑、格式與範例。

## 非目標

- 不把 `VAULT_TOKEN`、密碼、API key 等 secret 放入設定範例。
- 不自動登入 Vault。
- 不自動切換 Kubernetes context 或 Terraform workspace，除非使用者在 YAML 中明確設定對應 env。
- 不修改 `~/.aws/config` 或 `~/.aws/credentials`。
- 不支援從遠端服務讀取設定。

## 設定檔路徑

預設讀取：

```text
~/.aws/aws-region-change-env.yaml
```

## YAML 格式

使用 `profiles` 作為最上層 key。每個 profile 對應一組環境變數清單，每筆項目包含 `name` 與 `value`：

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

## 驗收條件

- 選擇 `project-alpha-dev-profile` 時，stdout 會包含 `VAULT_ADDR`。
- 選擇沒有 YAML 設定的 profile 時，只輸出 AWS 相關變數。
- YAML 檔不存在時，程式仍可正常切換 AWS profile。
- YAML 格式錯誤時，程式應回傳錯誤並避免輸出部分 export。
- 不合法的 env key 不得輸出。
- `go test ./...` 與 `go vet ./...` 通過。
