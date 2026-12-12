package assets

import "embed"

//go:embed emojis/*.png templates
var Files embed.FS

//go:embed bcc.svg
var CozySVG string
