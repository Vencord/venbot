package utils

import (
	"math"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/diamondburned/arikawa/v3/discord"
)

var (
	textMIME = regexp.MustCompile(`^application/([\w.+-]+\+)?(json|xml|yaml|javascript)$`)
	textExt  = regexp.MustCompile(`(?i)\.(txt|md|log|csv|tsv|json|jsonl|ya?ml|toml|xml|html|css|js|ts|py|sh)$`)
	imageExt = regexp.MustCompile(`(?i)\.(png|jpe?g|webp|gif|avif)$`)
)

func AttachmentType(file discord.Attachment) string {
	mime, _, _ := strings.Cut(strings.ToLower(file.ContentType), ";")
	if mime == "" || mime == "application/octet-stream" {
		switch {
		case textExt.MatchString(file.Filename):
			return "text/plain"
		case imageExt.MatchString(file.Filename):
			return "image/" + strings.ToLower(strings.TrimPrefix(filepath.Ext(file.Filename), "."))
		}
	}

	return mime
}

func IsTextType(mime string) bool {
	return strings.HasPrefix(mime, "text/") || textMIME.MatchString(mime)
}

func ThumbnailURL(file discord.Attachment) (string, error) {
	supported := []string{"image/png", "image/jpeg", "image/webp", "image/gif"}
	fits := file.Size <= 8<<20 && file.Width*file.Height <= 32_000_000
	if fits && slices.Contains(supported, AttachmentType(file)) {
		return file.URL, nil
	}

	proxy, err := url.Parse(file.Proxy)
	if err != nil {
		return "", err
	}

	params := proxy.Query()
	params.Set("format", "jpeg")
	if file.Width > 0 && file.Height > 0 {
		scale := 768 / float64(max(file.Width, file.Height, 768))
		params.Set("width", strconv.Itoa(max(1, int(math.Round(float64(file.Width)*scale)))))
		params.Set("height", strconv.Itoa(max(1, int(math.Round(float64(file.Height)*scale)))))
	}

	proxy.RawQuery = params.Encode()
	return proxy.String(), nil
}
