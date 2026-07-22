package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"gopkg.in/yaml.v3"
)

// Profile represents an AWS profile with its associated region.
type Profile struct {
	Name   string // Profile name
	Region string // AWS region
}

type ExtraEnvConfig struct {
	Profiles map[string][]ExtraEnv `yaml:"profiles"`
}

type ExtraEnv struct {
	Name  string `yaml:"name"`
	Value string `yaml:"value"`
}

type viewMode int

const (
	profileListMode viewMode = iota
	envListMode
	envEditMode
)

// Theme defines color scheme for the TUI.
type Theme struct {
	Name           string `json:"name"`
	CursorFg       string `json:"cursor_fg"`
	CursorBg       string `json:"cursor_bg"`
	SelectedLineFg string `json:"selected_line_fg"`
	SelectedLineBg string `json:"selected_line_bg"`
	CurrentMarkFg  string `json:"current_mark_fg"`
	TitleFg        string `json:"title_fg"`
}

// defaultThemes contains built-in color schemes.
var defaultThemes = map[string]Theme{
	"catppuccin": {
		Name:           "catppuccin",
		CursorFg:       "#11111b",
		CursorBg:       "#f5c2e7",
		SelectedLineFg: "#11111b",
		SelectedLineBg: "#cba6f7",
		CurrentMarkFg:  "#94e2d5",
		TitleFg:        "#f9e2af",
	},
	"dracula": {
		Name:           "dracula",
		CursorFg:       "#282a36",
		CursorBg:       "#ff79c6",
		SelectedLineFg: "#282a36",
		SelectedLineBg: "#bd93f9",
		CurrentMarkFg:  "#8be9fd",
		TitleFg:        "#f1fa8c",
	},
	"nord": {
		Name:           "nord",
		CursorFg:       "#2e3440",
		CursorBg:       "#ebcb8b",
		SelectedLineFg: "#2e3440",
		SelectedLineBg: "#88c0d0",
		CurrentMarkFg:  "#a3be8c",
		TitleFg:        "#ebcb8b",
	},
	"gruvbox": {
		Name:           "gruvbox",
		CursorFg:       "#282828",
		CursorBg:       "#fabd2f",
		SelectedLineFg: "#282828",
		SelectedLineBg: "#83a598",
		CurrentMarkFg:  "#83a598",
		TitleFg:        "#fabd2f",
	},
}

// model holds the application state for BubbleTea.
type model struct {
	profiles       []Profile
	cursor         int
	selected       int    // -1 indicates no selection
	currentProfile string // Current AWS_PROFILE from environment
	ready          bool   // Reserved for future use
	theme          Theme
	themeNames     []string
	themeIndex     int
	mode           viewMode
	envCursor      int
	editField      int
	editingEnv     int
	envDraftName   string
	envDraftValue  string
	envDirty       bool
	envError       string
	extraEnvConfig ExtraEnvConfig
	extraEnvPath   string
}

var renderer = lipgloss.NewRenderer(os.Stderr)
var envNamePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
var version = "dev"

func handleCLIArgs(args []string, stdout io.Writer) bool {
	for _, arg := range args {
		switch arg {
		case "-v", "--version", "version":
			fmt.Fprintf(stdout, "awsRegionChange %s\n", version)
			return true
		case "-h", "--help", "help":
			fmt.Fprintln(stdout, "Usage: awsRegionChange")
			fmt.Fprintln(stdout, "       awsRegionChange --version")
			fmt.Fprintln(stdout, "       awsRegionChange --help")
			return true
		}
	}
	return false
}

// getExtraEnvConfigPath returns the path to profile extra env configuration.
func getExtraEnvConfigPath() (string, error) {
	if path := os.Getenv("AWS_REGION_CHANGE_EXTRA_ENV_FILE"); path != "" {
		return path, nil
	}

	usr, err := user.Current()
	if err != nil {
		return "", fmt.Errorf("get user home directory: %w", err)
	}
	return filepath.Join(usr.HomeDir, ".aws", "aws-region-change-env.yaml"), nil
}

// getThemePrefPath returns the path to the theme preference file.
func getThemePrefPath() (string, error) {
	usr, err := user.Current()
	if err != nil {
		return "", fmt.Errorf("get user home directory: %w", err)
	}
	return filepath.Join(usr.HomeDir, ".aws", "aws-region-change-pref.json"), nil
}

// saveThemePreference persists the user's theme choice to disk.
func saveThemePreference(themeName string) error {
	prefPath, err := getThemePrefPath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(prefPath), 0o755); err != nil {
		return fmt.Errorf("create preference directory: %w", err)
	}

	pref := map[string]string{"theme": themeName}
	data, err := json.MarshalIndent(pref, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal theme preference: %w", err)
	}

	if err := os.WriteFile(prefPath, data, 0o644); err != nil {
		return fmt.Errorf("write theme preference: %w", err)
	}
	return nil
}

// loadThemePreference reads the saved theme preference from disk.
// Returns empty string if no preference file exists.
func loadThemePreference() string {
	prefPath, err := getThemePrefPath()
	if err != nil {
		return ""
	}

	data, err := os.ReadFile(prefPath)
	if err != nil {
		return "" // No preference file exists
	}

	var pref map[string]string
	if err := json.Unmarshal(data, &pref); err != nil {
		return ""
	}
	return pref["theme"]
}

// loadTheme loads the theme configuration based on priority:
// 1. AWS_REGION_CHANGE_THEME environment variable
// 2. Saved user preference
// 3. Default theme (catppuccin)
func loadTheme() Theme {
	usr, err := user.Current()
	if err != nil {
		return defaultThemes["catppuccin"]
	}
	themePath := filepath.Join(usr.HomeDir, ".aws", "aws-region-change-theme.json")

	// Priority order: env var > saved preference > default
	themeName := os.Getenv("AWS_REGION_CHANGE_THEME")
	if themeName == "" {
		themeName = loadThemePreference()
	}
	if themeName == "" {
		themeName = "catppuccin"
	}

	// Try to load custom themes from file
	if data, err := os.ReadFile(themePath); err == nil {
		var customThemes map[string]Theme
		if err := json.Unmarshal(data, &customThemes); err == nil {
			if theme, ok := customThemes[themeName]; ok {
				return theme
			}
		}
	}

	// Use built-in theme
	if theme, ok := defaultThemes[themeName]; ok {
		return theme
	}

	// Fallback to catppuccin if theme not found
	return defaultThemes["catppuccin"]
}

func parseExtraEnvConfig(r io.Reader) (ExtraEnvConfig, error) {
	var cfg ExtraEnvConfig
	if err := yaml.NewDecoder(r).Decode(&cfg); err != nil {
		return ExtraEnvConfig{}, fmt.Errorf("parse extra env YAML: %w", err)
	}
	if cfg.Profiles == nil {
		cfg.Profiles = map[string][]ExtraEnv{}
	}

	for profile, envs := range cfg.Profiles {
		if err := validateExtraEnvList(profile, envs); err != nil {
			return ExtraEnvConfig{}, err
		}
	}

	return cfg, nil
}

func loadExtraEnvConfig(path string) (ExtraEnvConfig, error) {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return ExtraEnvConfig{Profiles: map[string][]ExtraEnv{}}, nil
		}
		return ExtraEnvConfig{}, fmt.Errorf("open extra env config: %w", err)
	}
	defer file.Close()

	return parseExtraEnvConfig(file)
}

func saveExtraEnvConfig(path string, cfg ExtraEnvConfig) error {
	if cfg.Profiles == nil {
		cfg.Profiles = map[string][]ExtraEnv{}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create extra env config directory: %w", err)
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshal extra env YAML: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write extra env config: %w", err)
	}
	return nil
}

func validateExtraEnvList(profile string, envs []ExtraEnv) error {
	seen := map[string]struct{}{}
	for _, env := range envs {
		if !envNamePattern.MatchString(env.Name) {
			return fmt.Errorf("invalid env name for profile %q: %q", profile, env.Name)
		}
		if _, ok := seen[env.Name]; ok {
			return fmt.Errorf("duplicate env name for profile %q: %q", profile, env.Name)
		}
		seen[env.Name] = struct{}{}
	}
	return nil
}

func extraEnvForProfile(cfg ExtraEnvConfig, profileName string) []ExtraEnv {
	if cfg.Profiles == nil {
		return nil
	}
	return cfg.Profiles[profileName]
}

func setExtraEnvForProfile(cfg ExtraEnvConfig, profileName string, envs []ExtraEnv) (ExtraEnvConfig, error) {
	if err := validateExtraEnvList(profileName, envs); err != nil {
		return ExtraEnvConfig{}, err
	}
	if cfg.Profiles == nil {
		cfg.Profiles = map[string][]ExtraEnv{}
	}
	if len(envs) == 0 {
		delete(cfg.Profiles, profileName)
		return cfg, nil
	}

	cfg.Profiles[profileName] = append([]ExtraEnv(nil), envs...)
	return cfg, nil
}

// createStyles generates lipgloss styles based on the given theme.
func createStyles(theme Theme) (cursorStyle, selectedLineStyle, currentStyle, titleStyle lipgloss.Style) {
	cursorStyle = renderer.NewStyle().
		Foreground(lipgloss.Color(theme.CursorFg)).
		Background(lipgloss.Color(theme.CursorBg)).
		Bold(true)

	selectedLineStyle = renderer.NewStyle().
		Foreground(lipgloss.Color(theme.SelectedLineFg)).
		Background(lipgloss.Color(theme.SelectedLineBg)).
		Bold(true)

	currentStyle = renderer.NewStyle().
		Foreground(lipgloss.Color(theme.CurrentMarkFg)).
		Bold(true)

	titleStyle = renderer.NewStyle().
		Foreground(lipgloss.Color(theme.TitleFg)).
		Bold(true).
		Underline(true)

	return
}

// parseAWSConfig 以 section 為單位解析，避免沒有 region 的 profile 被忽略。
func parseAWSConfig(r io.Reader) ([]Profile, error) {
	var profiles []Profile
	current := ""
	region := ""
	hasSection := false

	flush := func() {
		if hasSection && current != "" {
			profiles = append(profiles, Profile{Name: current, Region: region})
		}
	}

	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}

		if strings.HasPrefix(line, "[") && strings.Contains(line, "]") {
			flush()
			section := strings.TrimSpace(line[1:strings.Index(line, "]")])
			current = strings.TrimPrefix(section, "profile ")
			region = ""
			hasSection = current != ""
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		if key == "region" {
			region = strings.TrimSpace(parts[1])
		}
	}

	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("scan AWS config: %w", err)
	}

	flush()
	return profiles, nil
}

// loadProfiles reads AWS profiles from ~/.aws/config and returns them
// along with the current profile from AWS_PROFILE environment variable.
func loadProfiles() ([]Profile, string, error) {
	usr, err := user.Current()
	if err != nil {
		return nil, "", fmt.Errorf("get user home directory: %w", err)
	}
	cfgPath := filepath.Join(usr.HomeDir, ".aws", "config")

	file, err := os.Open(cfgPath)
	if err != nil {
		return nil, "", fmt.Errorf("open AWS config: %w", err)
	}
	defer file.Close()

	var currProfile string

	// Get current profile from environment, default to "default"
	if os.Getenv("AWS_PROFILE") != "" {
		currProfile = os.Getenv("AWS_PROFILE")
	} else {
		currProfile = "default"
	}

	profiles, err := parseAWSConfig(file)
	if err != nil {
		return nil, "", err
	}

	return profiles, currProfile, nil
}

// initialModel creates the initial application state.
func initialModel() model {
	profiles, current, err := loadProfiles()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// Load theme configuration
	theme := loadTheme()

	// Build available theme names list
	themeNames := []string{"catppuccin", "dracula", "nord", "gruvbox"}
	themeIndex := 0
	for i, name := range themeNames {
		if name == theme.Name {
			themeIndex = i
			break
		}
	}

	// Default cursor position to 0
	cursor := 0
	// Move cursor to current profile if found
	for i, p := range profiles {
		if p.Name == current {
			cursor = i
			break
		}
	}

	return model{
		profiles:       profiles,
		cursor:         cursor,
		selected:       -1,
		currentProfile: current,
		ready:          false,
		theme:          theme,
		themeNames:     themeNames,
		themeIndex:     themeIndex,
		mode:           profileListMode,
	}
}

// Init implements tea.Model interface. No initial commands needed.
func (m model) Init() tea.Cmd {
	return nil
}

// Update handles keyboard input and updates the model state.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch m.mode {
		case profileListMode:
			return m.updateProfileList(msg)
		case envListMode:
			return m.updateEnvList(msg)
		case envEditMode:
			return m.updateEnvEdit(msg)
		}
	}

	return m, nil
}

func (m model) updateProfileList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit

	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}

	case "down", "j":
		if m.cursor < len(m.profiles)-1 {
			m.cursor++
		}

	case "enter":
		m.selected = m.cursor
		return m, tea.Quit

	case "e":
		if len(m.profiles) == 0 {
			return m, nil
		}
		if err := m.loadEnvEditor(); err != nil {
			m.envError = err.Error()
			return m, nil
		}
		m.mode = envListMode

	case "t":
		// Cycle through themes
		m.themeIndex = (m.themeIndex + 1) % len(m.themeNames)
		themeName := m.themeNames[m.themeIndex]
		if theme, ok := defaultThemes[themeName]; ok {
			m.theme = theme
			// Save theme preference; ignore error to avoid breaking UX
			_ = saveThemePreference(themeName)
		}
	}

	return m, nil
}

func (m *model) loadEnvEditor() error {
	path, err := getExtraEnvConfigPath()
	if err != nil {
		return err
	}

	cfg, err := loadExtraEnvConfig(path)
	if err != nil {
		return err
	}

	m.extraEnvPath = path
	m.extraEnvConfig = cfg
	m.envCursor = 0
	m.envDirty = false
	m.envError = ""
	return nil
}

func (m model) updateEnvList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	envs := m.currentExtraEnv()
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit

	case "esc":
		m.mode = profileListMode
		m.envDirty = false
		m.envError = ""

	case "up", "k":
		if m.envCursor > 0 {
			m.envCursor--
		}

	case "down", "j":
		if m.envCursor < len(envs)-1 {
			m.envCursor++
		}

	case "a":
		m.mode = envEditMode
		m.editingEnv = -1
		m.editField = 0
		m.envDraftName = ""
		m.envDraftValue = ""
		m.envError = ""

	case "enter":
		if len(envs) == 0 {
			return m, nil
		}
		env := envs[m.envCursor]
		m.mode = envEditMode
		m.editingEnv = m.envCursor
		m.editField = 0
		m.envDraftName = env.Name
		m.envDraftValue = env.Value
		m.envError = ""

	case "d":
		if len(envs) == 0 {
			return m, nil
		}
		envs = append(envs[:m.envCursor], envs[m.envCursor+1:]...)
		if m.envCursor >= len(envs) && m.envCursor > 0 {
			m.envCursor--
		}
		if err := m.setCurrentExtraEnv(envs); err != nil {
			m.envError = err.Error()
			return m, nil
		}
		m.envDirty = true
		m.envError = ""

	case "s":
		if err := saveExtraEnvConfig(m.extraEnvPath, m.extraEnvConfig); err != nil {
			m.envError = err.Error()
			return m, nil
		}
		m.envDirty = false
		m.envError = "saved"
	}

	return m, nil
}

func (m model) updateEnvEdit(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit

	case "esc":
		m.mode = envListMode
		m.envDraftName = ""
		m.envDraftValue = ""
		m.envError = ""

	case "tab", "shift+tab", "up", "down":
		if m.editField == 0 {
			m.editField = 1
		} else {
			m.editField = 0
		}

	case "enter":
		if m.editField == 0 {
			m.editField = 1
			return m, nil
		}
		if err := m.applyEnvDraft(); err != nil {
			m.envError = err.Error()
			return m, nil
		}
		m.mode = envListMode
		m.envDirty = true
		m.envError = ""

	case "backspace":
		if m.editField == 0 {
			m.envDraftName = trimLastRune(m.envDraftName)
		} else {
			m.envDraftValue = trimLastRune(m.envDraftValue)
		}

	default:
		if len(msg.Runes) > 0 {
			if m.editField == 0 {
				m.envDraftName += string(msg.Runes)
			} else {
				m.envDraftValue += string(msg.Runes)
			}
		}
	}

	return m, nil
}

func (m *model) applyEnvDraft() error {
	name := strings.TrimSpace(m.envDraftName)
	value := strings.TrimSpace(m.envDraftValue)
	if name == "" {
		return fmt.Errorf("env name is required")
	}

	envs := m.currentExtraEnv()
	next := append([]ExtraEnv(nil), envs...)
	env := ExtraEnv{Name: name, Value: value}
	if m.editingEnv >= 0 {
		if m.editingEnv >= len(next) {
			return fmt.Errorf("env item no longer exists")
		}
		next[m.editingEnv] = env
	} else {
		next = append(next, env)
		m.envCursor = len(next) - 1
	}

	if err := m.setCurrentExtraEnv(next); err != nil {
		return err
	}
	return nil
}

func (m model) currentProfileName() string {
	if len(m.profiles) == 0 || m.cursor < 0 || m.cursor >= len(m.profiles) {
		return ""
	}
	return m.profiles[m.cursor].Name
}

func (m model) currentExtraEnv() []ExtraEnv {
	profileName := m.currentProfileName()
	if profileName == "" {
		return nil
	}
	return append([]ExtraEnv(nil), extraEnvForProfile(m.extraEnvConfig, profileName)...)
}

func (m *model) setCurrentExtraEnv(envs []ExtraEnv) error {
	profileName := m.currentProfileName()
	if profileName == "" {
		return fmt.Errorf("no profile selected")
	}
	cfg, err := setExtraEnvForProfile(m.extraEnvConfig, profileName, envs)
	if err != nil {
		return err
	}
	m.extraEnvConfig = cfg
	return nil
}

func trimLastRune(s string) string {
	if s == "" {
		return ""
	}
	runes := []rune(s)
	return string(runes[:len(runes)-1])
}

// View renders the TUI based on current model state.
func (m model) View() string {
	if len(m.profiles) == 0 {
		return "No AWS profiles found.\n"
	}
	if m.mode == envListMode {
		return m.viewEnvList()
	}
	if m.mode == envEditMode {
		return m.viewEnvEdit()
	}

	// Create styles based on current theme
	cursorStyle, selectedLineStyle, currentStyle, titleStyle := createStyles(m.theme)

	var b strings.Builder

	b.WriteString(titleStyle.Render("Select AWS Profile") + "\n\n")
	b.WriteString("Current: " + currentStyle.Render(m.currentProfile) + "\n\n")

	for i, p := range m.profiles {
		cursor := "  "
		if i == m.cursor {
			cursor = cursorStyle.Render("▶ ")
		}

		region := p.Region
		if region == "" {
			region = "region not set"
		}
		line := fmt.Sprintf("%s (%s)", p.Name, region)
		if p.Name == m.currentProfile {
			line += "  [current]"
		}

		if i == m.cursor {
			line = selectedLineStyle.Render(line)
		} else if p.Name == m.currentProfile {
			line = currentStyle.Render(line)
		}

		b.WriteString(cursor + line + "\n")
	}

	// Show current theme and help text
	themeInfo := fmt.Sprintf(" [Theme: %s]", m.theme.Name)
	b.WriteString("\n↑/↓ to navigate • Enter to select • e to edit env • t to change theme • q to quit" + currentStyle.Render(themeInfo) + "\n")
	return b.String()
}

func (m model) viewEnvList() string {
	cursorStyle, selectedLineStyle, currentStyle, titleStyle := createStyles(m.theme)
	profileName := m.currentProfileName()
	envs := m.currentExtraEnv()

	var b strings.Builder
	b.WriteString(titleStyle.Render("Edit env for "+profileName) + "\n\n")
	if len(envs) == 0 {
		b.WriteString("No extra env configured.\n")
	} else {
		for i, env := range envs {
			cursor := "  "
			if i == m.envCursor {
				cursor = cursorStyle.Render("▶ ")
			}
			line := fmt.Sprintf("%s = %s", env.Name, env.Value)
			if i == m.envCursor {
				line = selectedLineStyle.Render(line)
			}
			b.WriteString(cursor + line + "\n")
		}
	}

	if m.envError != "" {
		b.WriteString("\n" + currentStyle.Render(m.envError) + "\n")
	}
	dirty := ""
	if m.envDirty {
		dirty = currentStyle.Render(" [unsaved]")
	}
	b.WriteString("\n↑/↓ to navigate • a add • Enter edit • d delete • s save • Esc back" + dirty + "\n")
	return b.String()
}

func (m model) viewEnvEdit() string {
	cursorStyle, _, currentStyle, titleStyle := createStyles(m.theme)

	var b strings.Builder
	action := "Add env"
	if m.editingEnv >= 0 {
		action = "Edit env"
	}
	b.WriteString(titleStyle.Render(action+" for "+m.currentProfileName()) + "\n\n")

	nameCursor := "  "
	valueCursor := "  "
	if m.editField == 0 {
		nameCursor = cursorStyle.Render("▶ ")
	} else {
		valueCursor = cursorStyle.Render("▶ ")
	}

	b.WriteString(nameCursor + "name  = " + m.envDraftName + "\n")
	b.WriteString(valueCursor + "value = " + m.envDraftValue + "\n")

	if m.envError != "" {
		b.WriteString("\n" + currentStyle.Render(m.envError) + "\n")
	}
	b.WriteString("\nTab switch field • Enter confirm • Esc cancel\n")
	return b.String()
}

func exportCommands(prof Profile, extraEnv []ExtraEnv) (string, error) {
	if err := validateExtraEnvList(prof.Name, extraEnv); err != nil {
		return "", err
	}

	var b strings.Builder
	fmt.Fprintf(&b, "export AWS_PROFILE=%q\n", prof.Name)
	fmt.Fprintf(&b, "export AWS_REGION=%q\n", prof.Region)
	fmt.Fprintf(&b, "export AWS_DEFAULT_REGION=%q\n", prof.Region)
	for _, env := range extraEnv {
		fmt.Fprintf(&b, "export %s=%q\n", env.Name, env.Value)
	}
	return b.String(), nil
}

func selectedProfile(m model) (Profile, bool) {
	if m.selected < 0 || m.selected >= len(m.profiles) {
		return Profile{}, false
	}
	return m.profiles[m.selected], true
}

func main() {
	if handleCLIArgs(os.Args[1:], os.Stdout) {
		return
	}

	// Create initial model
	m := initialModel()

	// Output BubbleTea UI to stderr to avoid interfering with shell command substitution
	p := tea.NewProgram(m, tea.WithOutput(os.Stderr))

	final, err := p.Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	m = final.(model)

	prof, ok := selectedProfile(m)
	if !ok {
		return
	}

	extraEnvConfigPath, err := getExtraEnvConfigPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, "extra env config path error:", err)
		os.Exit(1)
	}

	extraEnvConfig, err := loadExtraEnvConfig(extraEnvConfigPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "extra env config error:", err)
		os.Exit(1)
	}

	exports, err := exportCommands(prof, extraEnvForProfile(extraEnvConfig, prof.Name))
	if err != nil {
		fmt.Fprintln(os.Stderr, "export error:", err)
		os.Exit(1)
	}

	fmt.Print(exports)
}
