package main

import (
	"io/fs"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Color palette variables assigned by rebuildStyles() from the resolved
// theme palette (see theme.go). Type is lipgloss.TerminalColor so the
// palette can hold ANSI values depending on the terminal's capability
// level.
var (
	// cursorBgColor is the cursor row's background band, applied by
	// view.go on top of whatever foreground the file type chose.
	cursorBgColor lipgloss.TerminalColor

	// filterCursorStyle is the filter input's inverted cursor character.
	filterCursorStyle lipgloss.Style
)

// Render functions for the various UI elements. Assigned by rebuildStyles().
var (
	rSection    func(...string) string
	rKey        func(...string) string
	rDesc       func(...string) string
	rCwd        func(...string) string
	rTopFill    func(...string) string
	rBottomFill func(...string) string

	cursorStyle lipgloss.Style
	selected    lipgloss.Style

	rTabSelected func(...string) string
	rTabActive   func(...string) string
	rTabInactive func(...string) string

	rCommand  func(...string) string
	riCommand func(...string) string

	rFilter  func(...string) string
	riFilter func(...string) string

	rFilterText func(...string) string

	rSort func(...string) string

	rHelp  func(...string) string
	riHelp func(...string) string

	rStats    func(...string) string
	rSelStats func(...string) string

	directory    lipgloss.Style
	symDirectory lipgloss.Style

	excel       lipgloss.Style
	wordDoc     lipgloss.Style
	pdf         lipgloss.Style
	fileDefault lipgloss.Style

	// For file modification time
	hourStyle  lipgloss.Style
	dayStyle   lipgloss.Style
	weekStyle  lipgloss.Style
	monthStyle lipgloss.Style
	yearStyle  lipgloss.Style

	// For file size
	byteStyle  lipgloss.Style
	kByteStyle lipgloss.Style
	mByteStyle lipgloss.Style
	gByteStyle lipgloss.Style
)

// fg builds a style with an optional foreground.
func fg(c lipgloss.TerminalColor) lipgloss.Style {
	s := lipgloss.NewStyle()
	if c != nil {
		s = s.Foreground(c)
	}
	return s
}

// applyAttrs applies SGR attribute codes (1 bold, 2 faint, 3 italic,
// 4 underline, 5 blink, 7 reverse, 9 strikethrough) to a style.
func applyAttrs(s lipgloss.Style, attrs []int) lipgloss.Style {
	for _, a := range attrs {
		switch a {
		case 1:
			s = s.Bold(true)
		case 2:
			s = s.Faint(true)
		case 3:
			s = s.Italic(true)
		case 4:
			s = s.Underline(true)
		case 5:
			s = s.Blink(true)
		case 7:
			s = s.Reverse(true)
		case 9:
			s = s.Strikethrough(true)
		}
	}
	return s
}

// fgStyled builds a style for a role's foreground: its color plus any
// attributes configured with it (e.g. "1;31" = bold red).
func fgStyled(role string) lipgloss.Style {
	if themeRoles == nil {
		return lipgloss.NewStyle()
	}
	st := themeRoles[role]
	return applyAttrs(fg(st.fg), st.fgAttrs)
}

// bgStyled builds a style for a role's background plus its attributes.
func bgStyled(role string) lipgloss.Style {
	if themeRoles == nil {
		return lipgloss.NewStyle()
	}
	st := themeRoles[role]
	s := lipgloss.NewStyle()
	if st.bg != nil {
		s = s.Background(st.bg)
	}
	return applyAttrs(s, st.bgAttrs)
}

// onBG returns s painted on the background of bgRole (a nil bg leaves
// the terminal's background).
func onBG(s lipgloss.Style, bgRole string) lipgloss.Style {
	if c := roleBG(bgRole); c != nil {
		s = s.Background(c)
	}
	return s
}

// pairStyled returns a pair role's foreground over its own background.
func pairStyled(role string) lipgloss.Style {
	return onBG(fgStyled(role), role)
}

// rebuildStyles assigns every style from the resolved theme palette.
// Called at startup (InitTheme) and on theme reload. Each UI element is
// painted by its own role, so roles no longer bleed into one another.
func rebuildStyles() {
	cursorBgColor = roleBG(roleCursor)

	// Filter input's inverted cursor character (pair role).
	filterCursorStyle = pairStyled(roleFilterCursor)

	// Heading bar: tabs, CWD path, filler.
	rCwd = onBG(fgStyled(rolePath), roleTopStatus).Render
	rTopFill = bgStyled(roleTopStatus).Render
	rBottomFill = bgStyled(roleBottomStatus).Render

	// Help popup: section headings, key names, descriptions.
	rSection = fgStyled(roleHelpH1).PaddingBottom(1).Render
	rKey = fgStyled(roleHelpShortcut).Render
	rDesc = fgStyled(roleHelpDescription).Render

	rTabActive = pairStyled(roleTabActive).Padding(0, 1).Render
	rTabSelected = pairStyled(roleTabSelected).Padding(0, 1).Render
	rTabInactive = onBG(fgStyled(roleTabInactive), roleTopStatus).Padding(0, 1).Render

	// Status bar: mode chips (with powerline-style separators painted in
	// the chip's own background color), filter text, stats.
	rCommand = pairStyled(roleMode).Padding(0, 1).Render
	riCommand = fg(roleBG(roleMode)).Background(roleBG(roleBottomStatus)).Render

	rFilter = pairStyled(roleMode).Padding(0, 1).Render
	riFilter = fg(roleBG(roleMode)).Background(roleBG(roleBottomStatus)).Render

	rFilterText = pairStyled(roleFilter).Render

	rSort = pairStyled(roleSortedStatus).Padding(0, 1).Render

	rHelp = pairStyled(roleHelpStatus).Padding(0, 1).Render
	riHelp = fg(roleBG(roleHelpStatus)).Background(roleBG(roleBottomStatus)).Render

	rStats = fgStyled(rolePosition).Padding(0, 1).Render
	rSelStats = pairStyled(roleSelectedStatus).Padding(0, 1).Render

	// File list: cursor row, selection, per-type foregrounds.
	cursorStyle = fgStyled(roleCursorMarker)
	selected = pairStyled(roleSelected)

	directory = fgStyled(roleFolder)
	symDirectory = fgStyled(roleSymlink)

	excel = fgStyled(roleExcel)
	wordDoc = fgStyled(roleWord)
	pdf = fgStyled(roleAcrobat)
	fileDefault = fgStyled(roleFile)

	// Modification-time columns: recent (h/d/w) vs months vs years.
	hourStyle = fgStyled(roleLastModifiedRecent)
	dayStyle = fgStyled(roleLastModifiedRecent)
	weekStyle = fgStyled(roleLastModifiedRecent)
	monthStyle = fgStyled(roleLastModified)
	yearStyle = fgStyled(roleLastModifiedOld)

	// Size columns: bytes, KB, MB, GB.
	byteStyle = fgStyled(roleSizeSmall)
	kByteStyle = fgStyled(roleSizeMedium)
	mByteStyle = fgStyled(roleSizeLarge)
	gByteStyle = fgStyled(roleSizeXLarge)
}

// return nerd font icon for filetype
func getIcon(dir string, file fs.DirEntry) string {
	if file.IsDir() {
		return ""
	}
	if isSymDir(dir, file) {
		return ""
	}

	if file.Type()&os.ModeSymlink != 0 {
		return ""
	}
	if file.Type()&os.ModeDevice != 0 {
		return ""
	}
	if file.Type()&os.ModeNamedPipe != 0 {
		return "󰟥"
	}

	if strings.HasSuffix(file.Name(), ".pdf") {
		return ""
	}
	if strings.HasSuffix(file.Name(), ".html") {
		return ""
	}
	if strings.HasSuffix(file.Name(), ".xml") {
		return ""
	}
	if strings.HasSuffix(file.Name(), ".htm") {
		return ""
	}
	if strings.HasSuffix(file.Name(), ".tgz") {
		return ""
	}
	if strings.HasSuffix(file.Name(), ".tar") {
		return ""
	}
	if strings.HasSuffix(file.Name(), ".zip") {
		return ""
	}
	if strings.HasSuffix(file.Name(), ".gz") {
		return ""
	}
	if strings.HasSuffix(file.Name(), ".bz2") {
		return ""
	}
	if strings.HasSuffix(file.Name(), ".txt") {
		return ""
	}
	if strings.HasSuffix(file.Name(), ".xlsx") {
		return "󰈛"
	}
	if strings.HasSuffix(file.Name(), ".xls") {
		return "󰈛"
	}
	if strings.HasSuffix(file.Name(), ".png") {
		return "󰈟"
	}
	if strings.HasSuffix(file.Name(), ".jpg") {
		return "󰈟"
	}
	if strings.HasSuffix(file.Name(), ".jepg") {
		return "󰈟"
	}
	if strings.HasSuffix(file.Name(), ".gif") {
		return "󰈟"
	}
	if strings.HasSuffix(file.Name(), ".webp") {
		return "󰈟"
	}

	//doc.WriteString("  file.bin\n")
	return "󰈔"
}
