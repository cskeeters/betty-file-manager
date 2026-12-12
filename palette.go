// Palette for bfm's theming.
//
// bfm's built-in defaults use ANSI palette colors only, so the terminal's
// theme decides what each slot renders. Each role below names one UI
// element. Values are plain ";"-separated SGR code lists, exactly as
// they appear in escape sequences:
//
//	folder        = "34"        # blue foreground
//	filter-cursor = "107"       # bright white background, fg untouched
//	tab-active    = "1;90;47"   # bold bright-black on white
//
//	30-37 / 90-97     foreground, palette slots 0-7 / 8-15
//	40-47 / 100-107   background, palette slots 0-7 / 8-15
//	38;5;N / 48;5;N   foreground/background, extended slot N (0-255)
//	38;2;r;g;b / 48;2;r;g;b   truecolor (frozen against theme changes)
//	1 2 3 4 5 7 9     attributes (bold, faint, italic, underline, blink,
//	                 reverse, strikethrough)
//
// Omitting a color leaves it alone; a value that names nothing is invalid.
//
// The terminal's theme (for example Omarchy) decides the actual RGB
// rendered for each ANSI slot, so bfm follows the desktop theme through
// the terminal palette.
//
// Users override roles via [theme.colors] in bfmrc.toml (see theme.go).

package main

import (
	"sort"
)

// Role kinds describe which part of a resolved value each role's renderer
// consumes. Parsing is uniform for all roles (see theme.go); the kinds
// only tell rebuildStyles which fields to read.
const ()

// Role names: one per UI element.
const (
	roleTabActive   = "tab-active"   // active tab (chip: fg on bg)
	roleTabSelected = "tab-selected" // current tab in command mode / "S" tab in selected mode
	roleTabInactive = "tab-inactive" // inactive tab text (on the top bar)
	rolePath        = "path"         // CWD text in the heading bar
	roleTopStatus   = "top-status"   // heading bar background

	roleFolder  = "folder"  // directory names
	roleSymlink = "symlink" // symlinked directory names
	roleWord    = "word"    // document names (txt/md/doc/docx)
	roleAcrobat = "acrobat" // PDF names
	roleExcel   = "excel"   // spreadsheet names
	roleFile    = "file"    // default file text

	roleCursorMarker = "cursor-marker" // the ">" cursor glyph
	roleCursor       = "cursor"        // cursor row background band
	roleSelected     = "selected"      // selected row (fg on bg)

	roleLastModifiedRecent = "last-modified-recent" // dates: hours/days/weeks old
	roleLastModified       = "last-modified"        // dates: months old
	roleLastModifiedOld    = "last-modified-old"    // dates: years old

	roleSizeSmall  = "size-small"  // byte sizes
	roleSizeMedium = "size-medium" // KB sizes
	roleSizeLarge  = "size-large"  // MB sizes
	roleSizeXLarge = "size-xlarge" // GB sizes

	roleBottomStatus   = "bottom-status"   // status bar background
	roleMode           = "mode"            // COMMAND/FILTER/SELECTED chips (fg on bg)
	roleFilter         = "filter"          // filter input text
	roleFilterCursor   = "filter-cursor"   // filter input cursor character (inverted block)
	rolePosition       = "position"        // "n/total" position stats
	roleSelectedStatus = "selected-status" // SEL:n chip
	roleSortedStatus   = "sorted-status"   // MOD/NAM/SIZ chip
	roleHelpStatus     = "help-status"     // HELP chip

	roleHelpH1          = "help-h1"          // help popup section headings
	roleHelpH2          = "help-h2"          // "Plugins:" subheading
	roleHelpShortcut    = "help-shortcut"    // help popup key names
	roleHelpDescription = "help-description" // help popup descriptions
)

// allRoles lists every palette role, for validation and --test-colors.
var allRoles = []string{
	roleTabActive, roleTabSelected, roleTabInactive, rolePath,
	roleTopStatus,
	roleFolder, roleSymlink, roleWord, roleAcrobat, roleExcel, roleFile,
	roleCursorMarker, roleCursor, roleSelected,
	roleLastModifiedRecent, roleLastModified, roleLastModifiedOld,
	roleSizeSmall, roleSizeMedium, roleSizeLarge, roleSizeXLarge,
	roleBottomStatus, roleMode, roleFilter, roleFilterCursor, rolePosition,
	roleSelectedStatus, roleSortedStatus, roleHelpStatus,
	roleHelpH1, roleHelpH2, roleHelpShortcut, roleHelpDescription,
}

// defaultRoles is the built-in bfm theme. Values are raw role strings in
// ";"-separated SGR form; see the package comment for the syntax. Each
// comment names the config role, as it appears under [theme.colors].
var defaultRoles = map[string]string{
	// Heading bar (top)
	roleTopStatus:   "38;5;238;48;5;238", // top-status
	rolePath:        "1;34",              // path
	roleTabActive:   "1;3;95;48;5;238",   // tab-active
	roleTabSelected: "1;3;31",            // tab-selected
	roleTabInactive: "2",                 // tab-inactive

	// File list
	roleFolder:  "94", // folder
	roleSymlink: "96", // symlink
	roleWord:    "94", // word
	roleAcrobat: "91", // acrobat
	roleExcel:   "92", // excel
	roleFile:    "37", // file

	roleCursorMarker: "34",       // cursor-marker
	roleCursor:       "48;5;238", // cursor
	roleSelected:     "1;30;43",  // selected

	roleLastModifiedRecent: "2",  // last-modified-recent
	roleLastModified:       "96", // last-modified
	roleLastModifiedOld:    "31", // last-modified-old

	roleSizeSmall:  "2",  // size-small
	roleSizeMedium: "94", // size-medium
	roleSizeLarge:  "93", // size-large
	roleSizeXLarge: "91", // size-xlarge

	// Status bar (bottom)
	roleBottomStatus:   "38;5;238;48;5;238", // bottom-status
	roleMode:           "1;30;44",           // mode
	roleFilter:         "1;3;32;100",        // filter
	roleFilterCursor:   "107",               // filter-cursor
	rolePosition:       "1;97",              // position
	roleSelectedStatus: "1;30;43",           // selected-status
	roleSortedStatus:   "1;30;42",           // sorted-status
	roleHelpStatus:     "1;97",              // help-status

	// Help popup
	roleHelpH1:          "33", // help-h1
	roleHelpH2:          "32", // help-h2
	roleHelpShortcut:    "36", // help-shortcut
	roleHelpDescription: "37", // help-description
}

// builtinPalette returns the built-in palette (raw role strings).
func builtinPalette() map[string]string {
	return copyPalette(defaultRoles)
}

func copyPalette(src map[string]string) map[string]string {
	p := make(map[string]string, len(src))
	for k, v := range src {
		p[k] = v
	}
	return p
}

// sortedRoles returns allRoles in stable order (used by --test-colors).
func sortedRoles() []string {
	roles := make([]string, len(allRoles))
	copy(roles, allRoles)
	sort.Strings(roles)
	return roles
}
