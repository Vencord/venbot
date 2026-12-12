package utils

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf16"

	"golang.org/x/text/cases"
	lang "golang.org/x/text/language"
)

func ToTitleCase(s string) string {
	return cases.Title(lang.English).String(s)
}

func UTF16Len(s string) int {
	n := 0
	for _, char := range s {
		n += utf16.RuneLen(char)
	}

	return n
}

func Truncate(s string, limit int) string {
	if UTF16Len(s) <= limit {
		return s
	}

	remaining := limit - 3
	for i, char := range s {
		remaining -= utf16.RuneLen(char)
		if remaining < 0 {
			return s[:i] + "..."
		}
	}

	return s
}

func StripIndent(content string) string {
	indent := len(content)
	for line := range strings.Lines(content) {
		if strings.TrimSpace(line) == "" {
			continue
		}

		width := len(line) - len(strings.TrimLeft(line, " \t"))
		if width == 0 {
			return strings.TrimSpace(content)
		}

		indent = min(indent, width)
	}

	var out strings.Builder
	for line := range strings.Lines(content) {
		if len(line) >= indent && strings.Trim(line[:indent], " \t") == "" {
			line = line[indent:]
		}

		out.WriteString(line)
	}

	return strings.TrimSpace(out.String())
}

// Prefix arguments used JavaScript Number, including decimal leading zeros and explicit bases.
func ParseNumber(raw string) float64 {
	if strings.ContainsRune(raw, '_') {
		return math.NaN()
	}

	if len(raw) > 2 && raw[0] == '0' && strings.ContainsRune("xXoObB", rune(raw[1])) {
		n, err := strconv.ParseUint(raw, 0, 64)
		if err != nil {
			return math.NaN()
		}

		return float64(n)
	}

	n, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsInf(n, 0) {
		return math.NaN()
	}

	return n
}
