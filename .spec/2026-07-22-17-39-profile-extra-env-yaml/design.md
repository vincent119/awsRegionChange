# Profile 額外環境變數 YAML 設定設計

## 設計概覽

新增一個可選 YAML 設定檔，用完整 AWS profile 名稱對應額外環境變數。工具選擇 profile 後，輸出順序如下：

1. `AWS_PROFILE`
2. `AWS_REGION`
3. `AWS_DEFAULT_REGION`
4. YAML 中該 profile 對應的額外 env

stdout 仍維持唯一 shell 整合管道，TUI 仍輸出到 stderr。

## 設定檔

預設路徑：

```text
~/.aws/aws-region-change-env.yaml
```

建議未來可透過環境變數覆蓋路徑：

```text
AWS_REGION_CHANGE_EXTRA_ENV_FILE
```

## YAML 結構

採用最小可讀格式：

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

解析後的資料模型：

```go
type ExtraEnvConfig struct {
	Profiles map[string][]ExtraEnv `yaml:"profiles"`
}

type ExtraEnv struct {
	Name  string `yaml:"name"`
	Value string `yaml:"value"`
}
```

## Profile 對應規則

第一版只使用完整 profile 名稱精準匹配：

```text
selected profile name == YAML top-level key
```

例如選到：

```text
project-alpha-dev-profile
```

只讀：

```yaml
profiles:
  project-alpha-dev-profile:
    - name: VAULT_ADDR
      value: https://vault-dev.example.com
```

暫不自動解析 `project` 或 `env`，避免 `shared-network-profile`、`default` 等非標準命名被錯誤推斷。

## Env key 驗證

只允許符合 shell 變數名稱規則的 key：

```text
^[A-Za-z_][A-Za-z0-9_]*$
```

範例：

- `VAULT_ADDR` 合法
- `TF_WORKSPACE` 合法
- `vault.addr` 不合法
- `1_ENV` 不合法

遇到不合法 key 時，建議回傳錯誤並停止輸出，避免 shell function eval 到不完整或不安全內容。

## Export 輸出

沿用現有 `%q` 輸出方式，確保空白與特殊字元會被 shell quote：

```bash
export VAULT_ADDR="https://vault-dev.example.com"
```

額外 env 輸出順序依 YAML list 順序保留：

```text
preserve list order
```

若同一個 profile 的 list 內重複設定相同 env key，後面的項目視為錯誤，避免輸出結果不明確。

## 錯誤處理

- YAML 檔不存在：視為沒有額外 env，不報錯。
- YAML 格式錯誤：回傳錯誤到 stderr，exit code 非 0。
- profile 沒有設定：只輸出 AWS 變數。
- env key 不合法：回傳錯誤到 stderr，exit code 非 0。

## 安全性

YAML 只應放非 secret 設定，例如：

- `VAULT_ADDR`
- `TF_WORKSPACE`
- `KUBE_NAMESPACE`

不建議放：

- `VAULT_TOKEN`
- `AWS_SECRET_ACCESS_KEY`
- 密碼
- API key

## 文件更新

README 需新增一節「額外環境變數設定」，說明：

- YAML 檔案路徑
- profile 對應格式
- `VAULT_ADDR` 範例
- 不應放 secrets
- YAML 檔不存在時不影響原本切換
