// Theme resolution for bfm.
//
// bfm uses ANSI palette colors only. The resolution chain (later layers
// override earlier ones, per role):
//
//	1. built-in defaults (defaultRoles)
//	2. bfmrc.toml [theme.colors] — role -> color overrides
//
// Role values are plain ";"-separated SGR code lists, exactly as they
// appear in escape sequences (e.g. "1;31;42" = bold red on green):
//
//	30-37 / 90-97       foreground, palette slots 0-7 / 8-15
//	40-47 / 100-107     background, palette slots 0-7 / 8-15
//	38;5;N / 48;5;N     foreground/background, extended slot N (0-255)
//	38;2;r;g;b / 48;2;r;g;b   foreground/background, truecolor (each
//	                    component 0-255; frozen against theme changes)
//	1 2 3 4 5 7 9       attributes (bold, faint, italic, underline,
//	                    blink, reverse, strikethrough)
//
// Omitting a color leaves it alone.
//
// bfm does not read Omarchy's colors.toml or any hex/RGB theme file. The
// terminal's theme (for example Omarchy) decides the actual RGB rendered
// for each ANSI slot bfm emits, so bfm follows the desktop theme through
// the terminal palette.
//
// On SIGUSR1 (e.g. from an Omarchy theme-set hook running `pkill -USR1 -x
// bfm`), ReloadTheme re-resolves and asks the UI to repaint so a running
// instance picks up the terminal's new palette.

package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// roleStyle is a role's resolved paint: foreground and/or background
// color with their SGR attribute codes.
type roleStyle struct {
	fg      lipgloss.TerminalColor
	fgAttrs []int
	bg      lipgloss.TerminalColor
	bgAttrs []int
}

// themeRoles is the resolved role -> paint table used by rebuildStyles.
var themeRoles map[string]roleStyle

// themeRaw keeps each role's resolved raw config string, for
// --test-colors output.
var themeRaw map[string]string

// InitTheme resolves the palette and builds styles. Call after LoadConfig.
func InitTheme() {
	resolveTheme()
	rebuildStyles()
}

// ReloadTheme re-resolves the palette and rebuilds styles. Safe to call
// repeatedly (SIGUSR1). bfm's colors are ANSI numbers that do not change
// when the terminal theme changes, so this primarily serves to trigger a
// repaint — letting the terminal re-render bfm's content under its new
// palette.
func ReloadTheme() {
	resolveTheme()
	rebuildStyles()
	log.Print("Theme: reloaded")
}

// resolveTheme builds themeRoles from the built-in defaults with
// [theme.colors] overrides applied.
func resolveTheme() {
	raw := builtinPalette()
	for role, v := range loadConfigColors() {
		raw[role] = v
	}

	roles := make(map[string]roleStyle, len(raw))
	for role, v := range raw {
		st, ok := parseRoleValue(v)
		if !ok {
			log.Printf("Theme: invalid value %q for role %q (want \";\"-separated SGR "+
				"codes: fg 30-37/90-97, bg 40-47/100-107, extended 38;5;N/48;5;N, "+
				"truecolor 38;2;r;g;b/48;2;r;g;b, attrs 1,2,3,4,5,7,9)", v, role)
			continue
		}
		roles[role] = st
	}
	themeRoles, themeRaw = roles, raw
}

// validANSIAttrs are the SGR attribute codes accepted in a role value.
var validANSIAttrs = map[int]bool{
	1: true, // bold
	2: true, // faint
	3: true, // italic
	4: true, // underline
	5: true, // blink
	7: true, // reverse
	9: true, // strikethrough
}

// parseRoleValue parses a role's raw value as a plain ";"-separated SGR
// code list, exactly as it would appear in an escape sequence:
//
//	30-37     foreground, palette slots 0-7
//	90-97     foreground, palette slots 8-15
//	40-47     background, palette slots 0-7
//	100-107   background, palette slots 8-15
//	38;5;N    foreground, extended slot N (0-255)
//	48;5;N    background, extended slot N
//	38;2;r;g;b / 48;2;r;g;b   truecolor (components 0-255)
//	1 2 3 4 5 7 9   attributes (bold, faint, italic, underline, blink,
//	               reverse, strikethrough); they apply to the whole cell
//
// Colors you don't name are left alone, so "107" is a bare bright-white
// background and "1" is bold with no color change.
func parseRoleValue(s string) (roleStyle, bool) {
	parts := strings.Split(s, ";")
	var st roleStyle
	var attrs []int
	seen := false
	for i := 0; i < len(parts); i++ {
		n, err := strconv.Atoi(strings.TrimSpace(parts[i]))
		if err != nil {
			return roleStyle{}, false
		}
		switch {
		case n >= 30 && n <= 37:
			st.fg, seen = lipgloss.Color(strconv.Itoa(n-30)), true
		case n >= 90 && n <= 97:
			st.fg, seen = lipgloss.Color(strconv.Itoa(n-82)), true // slots 8-15
		case n >= 40 && n <= 47:
			st.bg, seen = lipgloss.Color(strconv.Itoa(n-40)), true
		case n >= 100 && n <= 107:
			st.bg, seen = lipgloss.Color(strconv.Itoa(n-92)), true // slots 8-15
		case n == 38 || n == 48:
			// Extended palette 38;5;N / 48;5;N, or truecolor
			// 38;2;r;g;b / 48;2;r;g;b. Truecolor values are frozen
			// against terminal theme changes — the user asked for
			// exact RGB.
			if i+2 >= len(parts) {
				return roleStyle{}, false
			}
			kind, err1 := strconv.Atoi(strings.TrimSpace(parts[i+1]))
			if err1 != nil {
				return roleStyle{}, false
			}
			var c lipgloss.TerminalColor
			switch kind {
			case 5: // extended slot 0-255
				slot, err2 := strconv.Atoi(strings.TrimSpace(parts[i+2]))
				if err2 != nil || slot < 0 || slot > 255 {
					return roleStyle{}, false
				}
				c = lipgloss.Color(strconv.Itoa(slot))
				i += 2
			case 2: // truecolor r;g;b, each 0-255
				if i+4 >= len(parts) {
					return roleStyle{}, false
				}
				rgb := make([]int, 3)
				for j := range rgb {
					v, err := strconv.Atoi(strings.TrimSpace(parts[i+2+j]))
					if err != nil || v < 0 || v > 255 {
						return roleStyle{}, false
					}
					rgb[j] = v
				}
				c = lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", rgb[0], rgb[1], rgb[2]))
				i += 4
			default:
				return roleStyle{}, false
			}
			if n == 38 {
				st.fg = c
			} else {
				st.bg = c
			}
			seen = true
		case validANSIAttrs[n]:
			attrs = append(attrs, n)
		default:
			return roleStyle{}, false
		}
	}
	if !seen && len(attrs) == 0 {
		return roleStyle{}, false // nothing to apply
	}
	// SGR attributes apply to the whole cell, so both sides share them.
	st.fgAttrs, st.bgAttrs = attrs, attrs
	return st, true
}

// configValueToString normalizes a bfmrc.toml value (integer or string)
// to its raw config string. BurntSushi/toml decodes TOML integers as
// int64.
func configValueToString(value interface{}) (string, bool) {
	switch v := value.(type) {
	case string:
		return v, true
	case int:
		return strconv.Itoa(v), true
	case int64:
		return strconv.FormatInt(v, 10), true
	}
	return "", false
}

// loadConfigColors reads bfmrc.toml's [theme.colors] block. Keys are bfm
// role names (folder, tab-active, help-status, ...); values are raw
// SGR code-list strings (see parseRoleValue).
func loadConfigColors() map[string]string {
	if len(config.Theme.Colors) == 0 {
		return nil
	}

	p := make(map[string]string)
	for key, v := range config.Theme.Colors {
		if !isValidRole(key) {
			log.Printf("Theme: ignoring unknown role %q in [theme.colors]", key)
			continue
		}
		s, ok := configValueToString(v)
		if !ok {
			log.Printf("Theme: [theme.colors] %s has invalid value %v (want a number or string)", key, v)
			continue
		}
		p[key] = s
	}
	return p
}

func isValidRole(role string) bool {
	for _, r := range allRoles {
		if r == role {
			return true
		}
	}
	return false
}

// roleFG returns a role's foreground color (nil when the role paints
// no foreground).
func roleFG(role string) lipgloss.TerminalColor {
	if themeRoles == nil {
		return nil
	}
	return themeRoles[role].fg
}

// roleBG returns a role's background color (nil when the role paints
// no background).
func roleBG(role string) lipgloss.TerminalColor {
	if themeRoles == nil {
		return nil
	}
	return themeRoles[role].bg
}
