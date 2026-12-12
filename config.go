// This file code for reading the configuration file

package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Global variable with loaded config
var config Config

type WdReplacement struct {
	Real string
	Repl string
}

type Binding struct {
	Key     string `toml:"key"`
	Command string `toml:"command"`
}

type Plugin struct {
	Section string `toml:"section"`
	Command string `toml:"command"`
	Help    string `toml:"help"`
}

// ThemeConfig is the [theme] section of bfmrc.toml.
type ThemeConfig struct {
	// Colors holds role -> color overrides. Keys are bfm UI-element role
	// names (tab-active, folder, sorted-status, help-h1, ...); values are
	// strings of ";"-separated SGR codes, exactly as they appear in escape
	// sequences: "1;31;42" is bold red on green. Color codes: 30-37 and
	// 90-97 for foreground (palette slots 0-7 and 8-15), 40-47 and
	// 100-107 for background, 38;5;N / 48;5;N for extended slots 0-255,
	// and 38;2;r;g;b / 48;2;r;g;b for truecolor (components 0-255; a
	// truecolor value is frozen against terminal theme changes).
	// Attribute codes: 1 bold, 2 faint, 3 italic, 4 underline, 5 blink,
	// 7 reverse, 9 strikethrough. Colors you don't name are left alone.
	// For palette slots, the terminal's theme decides the actual RGB.
	Colors map[string]interface{} `toml:"colors"`
}

type Config struct {
	DefaultPlugins  bool            `toml:"default_plugins"`
	DefaultBindings bool            `toml:"default_bindings"`
	Plugins         []Plugin        `toml:"plugins"`
	Bindings        []Binding       `toml:"bindings"`
	WdReplacements  []WdReplacement `toml:"wd_replacements"`
	Theme           ThemeConfig     `toml:"theme"`
}

func LoadConfig() {
	log.Print("Loading Config")

	configPath := filepath.Join(home, ".config/bfm/bfmrc.toml")
	if _, err := os.Stat(configPath); err != nil {
		log.Print("Could not find bfmrc")
		SetDefaultBindings()
		return
	}

	_, err := toml.DecodeFile(configPath, &config)
	if err != nil {
		log.Print("Error parsing bfmrc")
		SetDefaultBindings()
		return
	}

	if config.DefaultPlugins {
		log.Print("Setting Default Plugins")
		SetDefaultPlugins()
	}

	if config.DefaultBindings {
		log.Print("Setting Default Bindings")
		SetDefaultBindings()
	}
}
