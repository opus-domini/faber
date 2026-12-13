package cli

import (
	"os"
	"strings"
)

const (
	ansiReset = "\033[0m"
	ansiBold  = "\033[1m"
	ansiDim   = "\033[2m"
	ansiRed   = "\033[31m"
	ansiGreen = "\033[32m"
)

type styler struct {
	enabled bool
}

func newStyler(stdoutIsTTY func() bool, asJSON bool) styler {
	if asJSON || stdoutIsTTY == nil || !stdoutIsTTY() {
		return styler{enabled: false}
	}
	return styler{enabled: colorAllowedByEnv()}
}

func colorAllowedByEnv() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if os.Getenv("CLICOLOR") == "0" {
		return false
	}
	return !isDumbTerm()
}

func isDumbTerm() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("TERM")), "dumb")
}

func (s styler) wrap(code, text string) string {
	if !s.enabled {
		return text
	}
	return code + text + ansiReset
}

func (s styler) badge(label string) string {
	switch label {
	case "PASS":
		return s.wrap(ansiGreen+ansiBold, label)
	case "FAIL":
		return s.wrap(ansiRed+ansiBold, label)
	default:
		return label
	}
}

func (s styler) hintLabel() string {
	return s.wrap(ansiDim, "Hint:")
}
