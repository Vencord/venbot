package utils

import (
	"html"
	"regexp"
	"strings"
)

var mainContent = regexp.MustCompile(`(?is)<main\b[^<>]*>(.*?)(?:</main>|$)`)

var markup = regexp.MustCompile(`(?is)<script\b.*?</script>|<style\b.*?</style>|<head\b.*?</head>|<svg\b.*?</svg>|<!--.*?-->|<[^<>]+>`)

func HTMLText(content string) string {
	if main := mainContent.FindStringSubmatch(content); main != nil {
		content = main[1]
	}

	content = html.UnescapeString(markup.ReplaceAllString(content, " "))
	return strings.Join(strings.Fields(content), " ")
}
