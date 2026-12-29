package docker

import (
	"regexp"
	"strings"
	"unicode"
)

const emptyOutput = "[empty output after cleaning]"

var ansiEscape = regexp.MustCompile(`\x1B[@-_][0-?]*[ -/]*[@-~]`)

type output string

func (o output) clean() string {
	cleaned := o.withoutANSI().printable()
	text := strings.TrimSpace(strings.ToValidUTF8(string(cleaned), ""))
	if text == "" {
		return emptyOutput
	}
	return text
}

func (o output) withoutANSI() output {
	return output(ansiEscape.ReplaceAllString(string(o), ""))
}

func (o output) printable() output {
	return output(strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) || r == '\n' || r == '\t' || r == '\r' {
			return r
		}
		return -1
	}, string(o)))
}
