package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestParseAWSConfigDefaultProfile(t *testing.T) {
	cfg := `
[default]
region = us-east-1
`

	profiles, err := parseAWSConfig(strings.NewReader(cfg))
	if err != nil {
		t.Fatalf("parseAWSConfig() error = %v", err)
	}

	want := []Profile{{Name: "default", Region: "us-east-1"}}
	assertProfiles(t, profiles, want)
}

func TestHandleCLIArgsVersion(t *testing.T) {
	version = "1.2.3"
	t.Cleanup(func() {
		version = "dev"
	})

	var out bytes.Buffer
	if handled := handleCLIArgs([]string{"--version"}, &out); !handled {
		t.Fatal("handleCLIArgs() handled = false, want true")
	}

	if got, want := out.String(), "awsRegionChange 1.2.3\n"; got != want {
		t.Fatalf("version output = %q, want %q", got, want)
	}
}

func TestHandleCLIArgsHelp(t *testing.T) {
	var out bytes.Buffer
	if handled := handleCLIArgs([]string{"--help"}, &out); !handled {
		t.Fatal("handleCLIArgs() handled = false, want true")
	}

	if !strings.Contains(out.String(), "Usage: awsRegionChange") {
		t.Fatalf("help output = %q, want usage", out.String())
	}
}

func TestParseAWSConfigNamedProfile(t *testing.T) {
	cfg := `
[profile dev]
region = ap-northeast-1
`

	profiles, err := parseAWSConfig(strings.NewReader(cfg))
	if err != nil {
		t.Fatalf("parseAWSConfig() error = %v", err)
	}

	want := []Profile{{Name: "dev", Region: "ap-northeast-1"}}
	assertProfiles(t, profiles, want)
}

func TestParseAWSConfigIncludesProfileWithoutRegion(t *testing.T) {
	cfg := `
[profile sso-dev]
sso_start_url = https://example.awsapps.com/start
sso_region = ap-northeast-1
sso_account_id = 123456789012
sso_role_name = Developer
`

	profiles, err := parseAWSConfig(strings.NewReader(cfg))
	if err != nil {
		t.Fatalf("parseAWSConfig() error = %v", err)
	}

	want := []Profile{{Name: "sso-dev", Region: ""}}
	assertProfiles(t, profiles, want)
}

func TestExportCommands(t *testing.T) {
	got, err := exportCommands(Profile{Name: "dev team", Region: "ap-northeast-1"}, nil)
	if err != nil {
		t.Fatalf("exportCommands() error = %v", err)
	}

	want := "export AWS_PROFILE=\"dev team\"\n" +
		"export AWS_REGION=\"ap-northeast-1\"\n" +
		"export AWS_DEFAULT_REGION=\"ap-northeast-1\"\n"

	if got != want {
		t.Fatalf("exportCommands() = %q, want %q", got, want)
	}
}

func TestParseExtraEnvConfig(t *testing.T) {
	cfg := `
profiles:
  project-alpha-dev-profile:
    - name: VAULT_ADDR
      value: https://vault-dev.example.com
    - name: TF_WORKSPACE
      value: project-alpha-dev
`

	got, err := parseExtraEnvConfig(strings.NewReader(cfg))
	if err != nil {
		t.Fatalf("parseExtraEnvConfig() error = %v", err)
	}

	envs := got.Profiles["project-alpha-dev-profile"]
	want := []ExtraEnv{
		{Name: "VAULT_ADDR", Value: "https://vault-dev.example.com"},
		{Name: "TF_WORKSPACE", Value: "project-alpha-dev"},
	}
	assertExtraEnv(t, envs, want)
}

func TestLoadExtraEnvConfigMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.yaml")

	got, err := loadExtraEnvConfig(path)
	if err != nil {
		t.Fatalf("loadExtraEnvConfig() error = %v", err)
	}

	if len(got.Profiles) != 0 {
		t.Fatalf("len(Profiles) = %d, want 0", len(got.Profiles))
	}
}

func TestParseExtraEnvConfigInvalidYAML(t *testing.T) {
	cfg := `
profiles:
  project-alpha-dev-profile:
    - name: VAULT_ADDR
      value: [invalid
`

	if _, err := parseExtraEnvConfig(strings.NewReader(cfg)); err == nil {
		t.Fatal("parseExtraEnvConfig() error = nil, want error")
	}
}

func TestExtraEnvForProfileExactMatch(t *testing.T) {
	cfg := ExtraEnvConfig{
		Profiles: map[string][]ExtraEnv{
			"project-alpha-dev-profile": {
				{Name: "VAULT_ADDR", Value: "https://vault-dev.example.com"},
			},
			"project-alpha-prod-profile": {
				{Name: "VAULT_ADDR", Value: "https://vault-prod.example.com"},
			},
		},
	}

	got := extraEnvForProfile(cfg, "project-alpha-dev-profile")
	want := []ExtraEnv{{Name: "VAULT_ADDR", Value: "https://vault-dev.example.com"}}
	assertExtraEnv(t, got, want)
}

func TestExtraEnvForProfileMissing(t *testing.T) {
	cfg := ExtraEnvConfig{
		Profiles: map[string][]ExtraEnv{
			"project-alpha-dev-profile": {
				{Name: "VAULT_ADDR", Value: "https://vault-dev.example.com"},
			},
		},
	}

	got := extraEnvForProfile(cfg, "shared-network-profile")
	if len(got) != 0 {
		t.Fatalf("len(extraEnv) = %d, want 0", len(got))
	}
}

func TestValidateExtraEnvList(t *testing.T) {
	envs := []ExtraEnv{
		{Name: "VAULT_ADDR", Value: "https://vault-dev.example.com"},
		{Name: "_PRIVATE_ENV", Value: "ok"},
		{Name: "ENV_1", Value: "ok"},
	}

	if err := validateExtraEnvList("project-alpha-dev-profile", envs); err != nil {
		t.Fatalf("validateExtraEnvList() error = %v", err)
	}
}

func TestValidateExtraEnvListInvalidName(t *testing.T) {
	envs := []ExtraEnv{{Name: "vault.addr", Value: "https://vault-dev.example.com"}}

	if err := validateExtraEnvList("project-alpha-dev-profile", envs); err == nil {
		t.Fatal("validateExtraEnvList() error = nil, want error")
	}
}

func TestValidateExtraEnvListDuplicateName(t *testing.T) {
	envs := []ExtraEnv{
		{Name: "VAULT_ADDR", Value: "https://vault-dev.example.com"},
		{Name: "VAULT_ADDR", Value: "https://vault-other.example.com"},
	}

	if err := validateExtraEnvList("project-alpha-dev-profile", envs); err == nil {
		t.Fatal("validateExtraEnvList() error = nil, want error")
	}
}

func TestExportCommandsWithExtraEnvPreservesOrder(t *testing.T) {
	got, err := exportCommands(
		Profile{Name: "project-alpha-dev-profile", Region: "ap-northeast-1"},
		[]ExtraEnv{
			{Name: "VAULT_ADDR", Value: "https://vault-dev.example.com"},
			{Name: "TF_WORKSPACE", Value: "project-alpha-dev"},
		},
	)
	if err != nil {
		t.Fatalf("exportCommands() error = %v", err)
	}

	want := "export AWS_PROFILE=\"project-alpha-dev-profile\"\n" +
		"export AWS_REGION=\"ap-northeast-1\"\n" +
		"export AWS_DEFAULT_REGION=\"ap-northeast-1\"\n" +
		"export VAULT_ADDR=\"https://vault-dev.example.com\"\n" +
		"export TF_WORKSPACE=\"project-alpha-dev\"\n"

	if got != want {
		t.Fatalf("exportCommands() = %q, want %q", got, want)
	}
}

func TestExportCommandsRejectsInvalidExtraEnv(t *testing.T) {
	if _, err := exportCommands(
		Profile{Name: "project-alpha-dev-profile", Region: "ap-northeast-1"},
		[]ExtraEnv{{Name: "1_ENV", Value: "bad"}},
	); err == nil {
		t.Fatal("exportCommands() error = nil, want error")
	}
}

func TestGetExtraEnvConfigPathOverride(t *testing.T) {
	path := filepath.Join(t.TempDir(), "extra.yaml")
	t.Setenv("AWS_REGION_CHANGE_EXTRA_ENV_FILE", path)

	got, err := getExtraEnvConfigPath()
	if err != nil {
		t.Fatalf("getExtraEnvConfigPath() error = %v", err)
	}

	if got != path {
		t.Fatalf("getExtraEnvConfigPath() = %q, want %q", got, path)
	}
}

func TestLoadExtraEnvConfigFromFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "extra.yaml")
	data := []byte(`
profiles:
  project-alpha-dev-profile:
    - name: VAULT_ADDR
      value: https://vault-dev.example.com
`)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	got, err := loadExtraEnvConfig(path)
	if err != nil {
		t.Fatalf("loadExtraEnvConfig() error = %v", err)
	}

	want := []ExtraEnv{{Name: "VAULT_ADDR", Value: "https://vault-dev.example.com"}}
	assertExtraEnv(t, got.Profiles["project-alpha-dev-profile"], want)
}

func TestSetExtraEnvForProfilePreservesOtherProfiles(t *testing.T) {
	cfg := ExtraEnvConfig{
		Profiles: map[string][]ExtraEnv{
			"project-alpha-dev-profile": {
				{Name: "VAULT_ADDR", Value: "https://vault-dev.example.com"},
			},
			"project-alpha-prod-profile": {
				{Name: "VAULT_ADDR", Value: "https://vault-prod.example.com"},
			},
		},
	}

	got, err := setExtraEnvForProfile(cfg, "project-alpha-dev-profile", []ExtraEnv{
		{Name: "VAULT_ADDR", Value: "https://vault-new.example.com"},
		{Name: "TF_WORKSPACE", Value: "project-alpha-dev"},
	})
	if err != nil {
		t.Fatalf("setExtraEnvForProfile() error = %v", err)
	}

	assertExtraEnv(t, got.Profiles["project-alpha-dev-profile"], []ExtraEnv{
		{Name: "VAULT_ADDR", Value: "https://vault-new.example.com"},
		{Name: "TF_WORKSPACE", Value: "project-alpha-dev"},
	})
	assertExtraEnv(t, got.Profiles["project-alpha-prod-profile"], []ExtraEnv{
		{Name: "VAULT_ADDR", Value: "https://vault-prod.example.com"},
	})
}

func TestSaveExtraEnvConfigCreatesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "extra.yaml")
	cfg := ExtraEnvConfig{
		Profiles: map[string][]ExtraEnv{
			"project-alpha-dev-profile": {
				{Name: "VAULT_ADDR", Value: "https://vault-dev.example.com"},
			},
		},
	}

	if err := saveExtraEnvConfig(path, cfg); err != nil {
		t.Fatalf("saveExtraEnvConfig() error = %v", err)
	}

	got, err := loadExtraEnvConfig(path)
	if err != nil {
		t.Fatalf("loadExtraEnvConfig() error = %v", err)
	}

	assertExtraEnv(t, got.Profiles["project-alpha-dev-profile"], cfg.Profiles["project-alpha-dev-profile"])
}

func TestModelEnvListAddItem(t *testing.T) {
	m := testModel()
	m = updateModel(t, m, keyRunes("a"))
	m = updateModel(t, m, keyRunes("V"))
	m = updateModel(t, m, keyRunes("A"))
	m = updateModel(t, m, keyRunes("U"))
	m = updateModel(t, m, keyRunes("L"))
	m = updateModel(t, m, keyRunes("T"))
	m = updateModel(t, m, keyRunes("_"))
	m = updateModel(t, m, keyRunes("A"))
	m = updateModel(t, m, keyRunes("D"))
	m = updateModel(t, m, keyRunes("D"))
	m = updateModel(t, m, keyRunes("R"))
	m = updateModel(t, m, keyType(tea.KeyEnter))
	m = updateModel(t, m, keyRunes("https://vault-dev.example.com"))
	m = updateModel(t, m, keyType(tea.KeyEnter))

	if m.mode != envListMode {
		t.Fatalf("mode = %v, want envListMode", m.mode)
	}
	assertExtraEnv(t, m.extraEnvConfig.Profiles["project-alpha-dev-profile"], []ExtraEnv{
		{Name: "VAULT_ADDR", Value: "https://vault-dev.example.com"},
	})
}

func TestModelProfileListEnterEnvList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "extra.yaml")
	if err := os.WriteFile(path, []byte(`
profiles:
  project-alpha-dev-profile:
    - name: VAULT_ADDR
      value: https://vault-dev.example.com
`), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	t.Setenv("AWS_REGION_CHANGE_EXTRA_ENV_FILE", path)

	m := model{
		profiles: []Profile{
			{Name: "project-alpha-dev-profile", Region: "ap-northeast-1"},
		},
		cursor:   0,
		selected: -1,
		theme:    defaultThemes["catppuccin"],
		mode:     profileListMode,
	}

	m = updateModel(t, m, keyRunes("e"))

	if m.mode != envListMode {
		t.Fatalf("mode = %v, want envListMode", m.mode)
	}
	assertExtraEnv(t, m.extraEnvConfig.Profiles["project-alpha-dev-profile"], []ExtraEnv{
		{Name: "VAULT_ADDR", Value: "https://vault-dev.example.com"},
	})
}

func TestModelEnvListDeleteItem(t *testing.T) {
	m := testModel()
	m.extraEnvConfig = ExtraEnvConfig{
		Profiles: map[string][]ExtraEnv{
			"project-alpha-dev-profile": {
				{Name: "VAULT_ADDR", Value: "https://vault-dev.example.com"},
				{Name: "TF_WORKSPACE", Value: "project-alpha-dev"},
			},
		},
	}
	m.envCursor = 0

	m = updateModel(t, m, keyRunes("d"))

	assertExtraEnv(t, m.extraEnvConfig.Profiles["project-alpha-dev-profile"], []ExtraEnv{
		{Name: "TF_WORKSPACE", Value: "project-alpha-dev"},
	})
}

func TestModelEnvListEditItem(t *testing.T) {
	m := testModel()
	m.extraEnvConfig = ExtraEnvConfig{
		Profiles: map[string][]ExtraEnv{
			"project-alpha-dev-profile": {
				{Name: "VAULT_ADDR", Value: "https://vault-dev.example.com"},
			},
		},
	}

	m = updateModel(t, m, keyType(tea.KeyEnter))
	m = updateModel(t, m, keyType(tea.KeyEnter))
	m = updateModel(t, m, keyRunes("/v2"))
	m = updateModel(t, m, keyType(tea.KeyEnter))

	assertExtraEnv(t, m.extraEnvConfig.Profiles["project-alpha-dev-profile"], []ExtraEnv{
		{Name: "VAULT_ADDR", Value: "https://vault-dev.example.com/v2"},
	})
}

func TestModelEnvListSaveWritesYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "extra.yaml")
	m := testModel()
	m.extraEnvPath = path
	m.extraEnvConfig = ExtraEnvConfig{
		Profiles: map[string][]ExtraEnv{
			"project-alpha-dev-profile": {
				{Name: "VAULT_ADDR", Value: "https://vault-dev.example.com"},
			},
			"project-alpha-prod-profile": {
				{Name: "VAULT_ADDR", Value: "https://vault-prod.example.com"},
			},
		},
	}
	m.envDirty = true

	m = updateModel(t, m, keyRunes("s"))

	if m.envDirty {
		t.Fatal("envDirty = true, want false")
	}

	got, err := loadExtraEnvConfig(path)
	if err != nil {
		t.Fatalf("loadExtraEnvConfig() error = %v", err)
	}
	assertExtraEnv(t, got.Profiles["project-alpha-dev-profile"], []ExtraEnv{
		{Name: "VAULT_ADDR", Value: "https://vault-dev.example.com"},
	})
	assertExtraEnv(t, got.Profiles["project-alpha-prod-profile"], []ExtraEnv{
		{Name: "VAULT_ADDR", Value: "https://vault-prod.example.com"},
	})
}

func TestModelEnvEditCancelDoesNotModifyList(t *testing.T) {
	m := testModel()
	m.extraEnvConfig = ExtraEnvConfig{
		Profiles: map[string][]ExtraEnv{
			"project-alpha-dev-profile": {
				{Name: "VAULT_ADDR", Value: "https://vault-dev.example.com"},
			},
		},
	}

	m = updateModel(t, m, keyRunes("a"))
	m = updateModel(t, m, keyRunes("TF_WORKSPACE"))
	m = updateModel(t, m, keyType(tea.KeyEsc))

	if m.mode != envListMode {
		t.Fatalf("mode = %v, want envListMode", m.mode)
	}
	assertExtraEnv(t, m.extraEnvConfig.Profiles["project-alpha-dev-profile"], []ExtraEnv{
		{Name: "VAULT_ADDR", Value: "https://vault-dev.example.com"},
	})
}

func TestSelectedProfileWithoutSelection(t *testing.T) {
	m := model{
		profiles: []Profile{{Name: "default", Region: "us-east-1"}},
		selected: -1,
	}

	if _, ok := selectedProfile(m); ok {
		t.Fatal("selectedProfile() ok = true, want false")
	}
}

func testModel() model {
	return model{
		profiles: []Profile{
			{Name: "project-alpha-dev-profile", Region: "ap-northeast-1"},
		},
		cursor:         0,
		selected:       -1,
		theme:          defaultThemes["catppuccin"],
		mode:           envListMode,
		extraEnvConfig: ExtraEnvConfig{Profiles: map[string][]ExtraEnv{}},
	}
}

func updateModel(t *testing.T, m model, msg tea.KeyMsg) model {
	t.Helper()

	updated, _ := m.Update(msg)
	next, ok := updated.(model)
	if !ok {
		t.Fatalf("Update() returned %T, want model", updated)
	}
	return next
}

func keyRunes(s string) tea.KeyMsg {
	return tea.KeyMsg(tea.Key{Type: tea.KeyRunes, Runes: []rune(s)})
}

func keyType(keyType tea.KeyType) tea.KeyMsg {
	return tea.KeyMsg(tea.Key{Type: keyType})
}

func assertExtraEnv(t *testing.T, got, want []ExtraEnv) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("len(extraEnv) = %d, want %d; extraEnv = %#v", len(got), len(want), got)
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("extraEnv[%d] = %#v, want %#v", i, got[i], want[i])
		}
	}
}

func assertProfiles(t *testing.T, got, want []Profile) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("len(profiles) = %d, want %d; profiles = %#v", len(got), len(want), got)
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("profiles[%d] = %#v, want %#v", i, got[i], want[i])
		}
	}
}
