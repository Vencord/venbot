package utils

import (
	"regexp"
	"strings"
)

var (
	linkEscapes   = strings.NewReplacer("(", "%28", ")", "%29", "\\", "%5C")
	linkMarkup    = regexp.MustCompile(`[\\*_~|<>\[\]\x60]`)
	spoilerMarker = regexp.MustCompile(`\|\|`)
)

func InlineCode(s string) string {
	return "``\u200b" + strings.ReplaceAll(s, "`", "\u200b`\u200b") + "\u200b``"
}

func EmbedSpaces(n int) string {
	return strings.Repeat(" \u200b", n)
}

func CodeBlock(s string) string {
	return LanguageBlock(s, "")
}

func LanguageBlock(s, language string) string {
	return "```" + language + "\n" + strings.ReplaceAll(s, "`", "`\u200b") + "```"
}

func CodeList(values []string) string {
	codes := make([]string, len(values))
	for i, value := range values {
		codes[i] = InlineCode(value)
	}

	return strings.Join(codes, ", ")
}

func InSpoiler(input string, pos int) bool {
	start := -1
	for _, marker := range spoilerMarker.FindAllStringIndex(input, -1) {
		i := marker[0]
		if i > 0 && input[i-1] == '\\' {
			continue
		}

		if start == -1 {
			start = i
		} else if start < pos && pos < i {
			return true
		} else {
			start = -1
		}
	}

	return false
}

func MaskedLink(label, url string) string {
	label = strings.Join(strings.Fields(label), " ")
	label = linkMarkup.ReplaceAllString(label, `\$0`)
	return "[" + label + "](<" + linkEscapes.Replace(url) + ">)"
}

func Spoiler(text string) string {
	for strings.Contains(text, "||") {
		text = strings.ReplaceAll(text, "||", "|\u200b|")
	}

	return "||" + text + "||"
}
