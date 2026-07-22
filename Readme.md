# AWS Region Change

[繁體中文](README.zh-TW.md)

Interactive AWS Profile and Region switcher built with Go, Bubble Tea, and Lipgloss.

## Features

- TUI interface for keyboard-driven terminal operation.
- Fast AWS Profile switching with arrow keys.
- Current profile marker based on `AWS_PROFILE`.
- Shell integration through export commands that can be applied with `eval`.
- Profile-specific extra environment variables such as `VAULT_ADDR`.
- Built-in themes: `catppuccin`, `dracula`, `nord`, and `gruvbox`.

## Installation

### Build from source

```bash
git clone <repository-url>
cd awsRegionChange
go build -o awsRegionChange
```

### Install to PATH

```bash
go install
```

Or copy the built binary manually:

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

## Usage

### Basic usage

```bash
awsRegionChange
```

Running the binary directly only prints export commands. To update the current shell, use the shell function below.

### Shell function

Add this to `~/.zshrc` or `~/.bashrc`:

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

Reload your shell configuration:

```bash
source ~/.zshrc  # or source ~/.bashrc
```

## Themes

Select a theme with an environment variable:

```bash
export AWS_REGION_CHANGE_THEME="dracula"
```

Available themes:

- `catppuccin`: soft high-contrast palette
- `dracula`: recognizable dark palette
- `nord`: low-noise cool palette
- `gruvbox`: warm retro palette

Press `t` in the TUI to cycle themes. The selected theme is saved to:

```text
~/.aws/aws-region-change-pref.json
```

Custom theme file:

```text
~/.aws/aws-region-change-theme.json
```

Example:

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

## Extra Environment Variables

Create this YAML file if extra environment variables should change with the selected AWS Profile:

```text
~/.aws/aws-region-change-env.yaml
```

Example:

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

When `project-alpha-dev-profile` is selected, the tool also prints:

```bash
export VAULT_ADDR="https://vault-dev.example.com"
```

Missing YAML files do not affect AWS Profile switching. Override the path with:

```bash
export AWS_REGION_CHANGE_EXTRA_ENV_FILE="$HOME/.config/aws-region-change/env.yaml"
```

Only store non-secret values such as `VAULT_ADDR`, `TF_WORKSPACE`, or `KUBE_NAMESPACE`. Do not store tokens, passwords, API keys, or AWS secrets.

## TUI Controls

Profile list:

- `↑/↓` or `k/j`: move cursor
- `Enter`: select profile and apply
- `e`: edit extra env for current profile
- `t`: cycle theme
- `q` or `Ctrl+C`: quit

Extra env editor:

- `↑/↓` or `k/j`: move env cursor
- `a`: add env
- `Enter`: edit selected env
- `d`: delete selected env
- `s`: save YAML
- `Esc`: discard unsaved changes and return

When adding or editing env:

- `Tab`: switch between `name` and `value`
- `Enter`: confirm field; completes edit on `value`
- `Esc`: cancel current add or edit

The tool writes structured YAML and does not preserve YAML comments.

## AWS Config Format

The tool reads `~/.aws/config` and supports both standard and shorthand sections:

```ini
[default]
region = us-east-1

[profile dev]
region = ap-northeast-1

[project-alpha-prod-profile]
region = us-west-2
```

`[profile dev]` maps to `AWS_PROFILE=dev`.

## Environment Variables

| Variable | Description | Default |
|---|---|---|
| `AWS_REGION_CHANGE_EXTRA_ENV_FILE` | Extra env YAML path | `~/.aws/aws-region-change-env.yaml` |
| `AWS_REGION_CHANGE_THEME` | Theme name | `catppuccin` |

## Release

GoReleaser builds macOS, Linux, and Windows artifacts, and updates Homebrew Cask plus Scoop manifests.

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- [Lipgloss](https://github.com/charmbracelet/lipgloss)
- [yaml.v3](https://gopkg.in/yaml.v3)

## License

MIT License

## Author

Vincent
