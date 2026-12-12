// bfm --test-colors: render the resolved theme as a swatch report so the
// user can see what the terminal actually displays.

package main

import (
	"fmt"
	"strconv"

	"github.com/charmbracelet/lipgloss"
)

func printTestColors() {
	printCodeRef()

	// Resolved theme roles
	fmt.Println("Resolved bfm theme roles:")
	for _, role := range sortedRoles() {
		// One styled run per row: the role's own style paints from the
		// name all the way through the raw value, padding included.
		textSt := fgStyled(role)
		if roleFG(role) != nil && roleBG(role) != nil {
			textSt = pairStyled(role)
		} else if roleFG(role) == nil && roleBG(role) != nil {
			textSt = bgStyled(role)
		}
		fmt.Printf("  %s\n", textSt.Render(fmt.Sprintf("%-20s  %s", role, themeRaw[role])))
	}
}

// printCodeRef prints the SGR codes a user can put in [theme.colors],
// each with a live swatch in its own color, so values can be picked by
// eye.
func printCodeRef() {
	// No color names — the code number is printed in its own color (fg)
	// or on its own color (bg), followed by a block swatch.
	cellFG := func(code, slot int) string {
		st := lipgloss.NewStyle().Foreground(lipgloss.Color(strconv.Itoa(slot)))
		return st.Render(fmt.Sprintf(" %3d ", code)) + st.Render("██")
	}
	cellBG := func(code, slot int) string {
		// The chip's background IS the swatch — no extra swatch area.
		// Text on the chip is black, except on the 40 (black) chip,
		// where black text would be invisible, so it keeps the default.
		st := lipgloss.NewStyle().Background(lipgloss.Color(strconv.Itoa(slot)))
		if code != 40 {
			st = st.Foreground(lipgloss.Color("0"))
		}
		return st.Render(fmt.Sprintf(" %3d ", code))
	}

	fmt.Println("SGR code reference for [theme.colors] values:")
	fmt.Println()
	fmt.Println("Attributes (combine with colors: \"1;31\" = bold red,")
	fmt.Println("             \"1;30;43\" = bold black on yellow):")
	attrs := []struct {
		code  int
		name  string
		apply func(lipgloss.Style) lipgloss.Style
	}{
		{1, "bold", func(s lipgloss.Style) lipgloss.Style { return s.Bold(true) }},
		{2, "faint", func(s lipgloss.Style) lipgloss.Style { return s.Faint(true) }},
		{3, "italic", func(s lipgloss.Style) lipgloss.Style { return s.Italic(true) }},
		{4, "underline", func(s lipgloss.Style) lipgloss.Style { return s.Underline(true) }},
		{5, "blink", func(s lipgloss.Style) lipgloss.Style { return s.Blink(true) }},
		{7, "reverse", func(s lipgloss.Style) lipgloss.Style { return s.Reverse(true) }},
		{9, "strikethrough", func(s lipgloss.Style) lipgloss.Style { return s.Strikethrough(true) }},
	}
	for i, a := range attrs {
		if i > 0 && i%4 == 0 {
			fmt.Println()
		}
		st := a.apply(lipgloss.NewStyle())
		fmt.Print(st.Render(fmt.Sprintf(" %d %-14s", a.code, a.name)))
	}
	fmt.Print("\n")

	fmt.Println("Foreground (e.g. folder = \"34\"):")
	for row := 0; row < 2; row++ {
		for i := 0; i < 4; i++ {
			fmt.Print(cellFG(30+row*4+i, row*4+i))
		}
		fmt.Println()
	}
	fmt.Println("Bright foreground (e.g. last-modified = \"96\"):")
	for row := 0; row < 2; row++ {
		for i := 0; i < 4; i++ {
			fmt.Print(cellFG(90+row*4+i, 8+row*4+i))
		}
		fmt.Println()
	}
	fmt.Println("Background (e.g. top-status = \"44\"):")
	for row := 0; row < 2; row++ {
		for i := 0; i < 4; i++ {
			fmt.Print(cellBG(40+row*4+i, row*4+i), " ")
		}
		fmt.Println()
	}
	fmt.Println("Bright background (e.g. filter-cursor = \"107\"):")
	for row := 0; row < 2; row++ {
		for i := 0; i < 4; i++ {
			fmt.Print(cellBG(100+row*4+i, 8+row*4+i), " ")
		}
		fmt.Println()
	}
	fmt.Println()
	fmt.Println("Extended palette (slots 16-255): \"38;5;N\" foreground,")
	fmt.Println("                                 \"48;5;N\" background")
	fmt.Print("  e.g. ")
	fmt.Println(lipgloss.NewStyle().Foreground(lipgloss.Color("200")).Render(" 38;5;200 "))
	fmt.Println()
	fmt.Println("Truecolor: \"38;2;r;g;b\" foreground,")
	fmt.Println("           \"48;2;r;g;b\" background (components 0-255)")
	fmt.Print("  e.g. ")
	fmt.Println(lipgloss.NewStyle().Foreground(lipgloss.Color("#4c9aff")).Render(" 38;2;76;154;255 "),
		lipgloss.NewStyle().Background(lipgloss.Color("#4c9aff")).Foreground(lipgloss.Color("0")).Render(" 48;2;76;154;255 "))
	fmt.Println()
	fmt.Println("Grayscale ramp (slots 232-255): \"38;5;N\" / \"48;5;N\",")
	fmt.Println("                                darkest (232) to lightest (255)")
	for row := 0; row < 3; row++ {
		for i := 0; i < 8; i++ {
			fmt.Print(cellFG(232+row*8+i, 232+row*8+i), " ")
		}
		fmt.Println()
	}
	fmt.Println()
}
