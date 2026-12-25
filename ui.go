package main

import (
	"fmt"
	"os"
)

// version is the current gozip version.
const version = "0.1.0"

// ANSI escape codes for colors. Only applied when output is a
// terminal and NO_COLOR is not set.
const (
	escReset  = "\033[0m"
	escRed    = "\033[31m"
	escGreen  = "\033[32m"
	escYellow = "\033[33m"
	escCyan   = "\033[36m"
	escGray   = "\033[90m"
	escBold   = "\033[1m"
)

// colorsEnabled is computed once at startup.
var colorsEnabled = detectColors()

// detectColors returns true when colors should be used.
// Order of checks:
//   1. NO_COLOR set        -> disable (standard)
//   2. FORCE_COLOR non-0   -> enable  (manual override)
//   3. TERM empty/dumb     -> disable
//   4. stdout or stderr TTY -> enable
func detectColors() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if v := os.Getenv("FORCE_COLOR"); v != "" && v != "0" {
		return true
	}
	term := os.Getenv("TERM")
	if term == "" || term == "dumb" {
		return false
	}
	// Enable when either stream is a terminal. This handles
	// setups where only one of the two was redirected.
	for _, f := range []*os.File{os.Stdout, os.Stderr} {
		fi, err := f.Stat()
		if err != nil {
			continue
		}
		if (fi.Mode() & os.ModeCharDevice) != 0 {
			return true
		}
	}
	return false
}

// colorize wraps s with the given ANSI code if colors are enabled.
func colorize(code, s string) string {
	if !colorsEnabled {
		return s
	}
	return code + s + escReset
}

func red(s string) string    { return colorize(escRed, s) }
func green(s string) string  { return colorize(escGreen, s) }
func yellow(s string) string { return colorize(escYellow, s) }
func cyan(s string) string   { return colorize(escCyan, s) }
func gray(s string) string   { return colorize(escGray, s) }
func bold(s string) string   { return colorize(escBold, s) }

// bigBanner is the ASCII logo shown in "gozip help".
// Uses Unicode block characters, so every line stays aligned
// in any monospace terminal.
const bigBanner = `
 ██████╗  ██████╗ ███████╗██╗      ██████╗ 
██╔════╝ ██╔═══██╗╚══███╔╝██║      ██╔══██╗
██║  ███╗██║   ██║  ███╔╝ ██║      ██████╔╝
██║   ██║██║   ██║ ███╔╝  ██║      ██╔═══╝ 
╚██████╔╝╚██████╔╝███████╗██║      ██║     
 ╚═════╝  ╚═════╝ ╚══════╝╚═╝      ╚═╝     
`

// showBanner prints the big logo and a short tagline.
func showBanner() {
	fmt.Println(cyan(bigBanner))
	fmt.Println(bold(gray("   v" + version + " - a small zip tool written in pure Go")))
	fmt.Println()
}