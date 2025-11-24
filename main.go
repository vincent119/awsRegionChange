package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Profile represents an AWS profile with its associated region.
type Profile struct {
	Name   string // Profile name
	Region string // AWS region
}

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
		CursorFg:       "#1e1e2e",
		CursorBg:       "#a6e3a1",
		SelectedLineFg: "#1e1e2e",
		SelectedLineBg: "#a6e3a1",
		CurrentMarkFg:  "#89b4fa",
		TitleFg:        "#f9e2af",
	},
	"dracula": {
		Name:           "dracula",
		CursorFg:       "#282a36",
		CursorBg:       "#50fa7b",
		SelectedLineFg: "#282a36",
		SelectedLineBg: "#50fa7b",
		CurrentMarkFg:  "#8be9fd",
		TitleFg:        "#f1fa8c",
	},
	"nord": {
		Name:           "nord",
		CursorFg:       "#2e3440",
		CursorBg:       "#88c0d0",
		SelectedLineFg: "#2e3440",
		SelectedLineBg: "#88c0d0",
		CurrentMarkFg:  "#81a1c1",
		TitleFg:        "#ebcb8b",
	},
	"gruvbox": {
		Name:           "gruvbox",
		CursorFg:       "#282828",
		CursorBg:       "#b8bb26",
		SelectedLineFg: "#282828",
		SelectedLineBg: "#b8bb26",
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
}

var renderer = lipgloss.NewRenderer(os.Stderr)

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

	var profiles []Profile
	var currProfile string
	current := ""

	// Get current profile from environment, default to "default"
	if os.Getenv("AWS_PROFILE") != "" {
		currProfile = os.Getenv("AWS_PROFILE")
	} else {
		currProfile = "default"
	}

	sc := bufio.NewScanner(file)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			current = strings.Trim(line, "[]")
			current = strings.TrimPrefix(current, "profile ")
		} else if strings.HasPrefix(line, "region") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				region := strings.TrimSpace(parts[1])
				profiles = append(profiles, Profile{Name: current, Region: region})
			}
		}
	}

	if err := sc.Err(); err != nil {
		return nil, "", fmt.Errorf("scan AWS config: %w", err)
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
	}

	return m, nil
}

// View renders the TUI based on current model state.
func (m model) View() string {
	if len(m.profiles) == 0 {
		return "No AWS profiles found.\n"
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

		line := fmt.Sprintf("%s (%s)", p.Name, p.Region)

		// Mark current profile
		if p.Name == m.currentProfile {
			line = currentStyle.Render(line + "  [current]")
		}

		// Highlight selected line
		if i == m.cursor {
			line = selectedLineStyle.Render(line)
		}

		b.WriteString(cursor + line + "\n")
	}

	// Show current theme and help text
	themeInfo := fmt.Sprintf(" [Theme: %s]", m.theme.Name)
	b.WriteString("\n↑/↓ to navigate • Enter to select • t to change theme • q to quit" + currentStyle.Render(themeInfo) + "\n")
	return b.String()
}

// writeExportsToFile writes export commands to a file for shell sourcing.
// The file path can be overridden via AWS_REGION_CHANGE_ENV_FILE environment variable.
func writeExportsToFile(prof Profile) error {
	path := os.Getenv("AWS_REGION_CHANGE_ENV_FILE")
	if path == "" {
		usr, err := user.Current()
		if err != nil {
			return fmt.Errorf("get user home directory: %w", err)
		}
		path = filepath.Join(usr.HomeDir, ".aws", "aws-region-change.env")
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create env file directory: %w", err)
	}

	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create env file: %w", err)
	}
	defer f.Close()

	fmt.Fprintf(f, "export AWS_PROFILE=%q\n", prof.Name)
	fmt.Fprintf(f, "export AWS_REGION=%q\n", prof.Region)
	fmt.Fprintf(f, "export AWS_DEFAULT_REGION=%q\n", prof.Region)
	return nil
}

func main() {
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

	// Exit if no selection was made
	if m.selected < 0 {
		return
	}

	prof := m.profiles[m.selected]

	// Write exports to file for shell function to source
	if err := writeExportsToFile(prof); err != nil {
		fmt.Fprintln(os.Stderr, "write env file error:", err)
	}

	// Also print to stdout for manual copy
	fmt.Printf("export AWS_PROFILE=%q\n", prof.Name)
	fmt.Printf("export AWS_REGION=%q\n", prof.Region)
	fmt.Printf("export AWS_DEFAULT_REGION=%q\n", prof.Region)
}
